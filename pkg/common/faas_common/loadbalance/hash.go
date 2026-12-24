/*
 * Copyright (c) Huawei Technologies Co., Ltd. 2025. All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package loadbalance provides consistent hash alogrithm
package loadbalance

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"sort"
	"sync"

	"frontend/pkg/common/faas_common/logger/log"
)

const (
	// MaxInstanceSize is the max instance size be stored in hash ring
	MaxInstanceSize = 100
	defaultMapSize  = 100
	// virtualNodeCount is how many points each node occupies on the
	// SimpleCHGeneric ring. One point per node skews traffic badly
	// (broken-stick), so each node is spread over many virtual points.
	virtualNodeCount = 256
	// virtualNodeHashBytes is how many leading bytes of the SHA-256 digest
	// form a virtual node's position on the ring.
	virtualNodeHashBytes = 4
)

type uint32Slice []uint32

// Len returns the size
func (u uint32Slice) Len() int {
	return len(u)
}

// Swap will swap two elements
func (u uint32Slice) Swap(i, j int) {
	if i < 0 || i >= len(u) || j < 0 || j >= len(u) {
		return
	}
	u[i], u[j] = u[j], u[i]
}

// Less returns true if i less than j
func (u uint32Slice) Less(i, j int) bool {
	if i < 0 || i >= len(u) || j < 0 || j >= len(u) {
		return false
	}
	return u[i] < u[j]
}

// virtualNode is one point of a real node on the SimpleCHGeneric ring.
type virtualNode struct {
	hash  uint32
	owner string
	index int
}

// SimpleCHGeneric is the simple generic consistent hash
type SimpleCHGeneric struct {
	nodes    []virtualNode
	owners   map[string]struct{}
	insMutex sync.RWMutex
}

// NewSimpleCHGeneric creates generic consistent hash
func NewSimpleCHGeneric() *SimpleCHGeneric {
	return &SimpleCHGeneric{
		nodes:  make([]virtualNode, 0, MaxInstanceSize*virtualNodeCount),
		owners: make(map[string]struct{}, defaultMapSize),
	}
}

// buildVirtualNodes spreads a real node over virtualNodeCount ring points.
// Points are placed with SHA-256 instead of CRC32: CRC32 is affine, so
// "name#i" keys with a shared prefix produce correlated points and keep the
// ring skewed.
func buildVirtualNodes(name string) []virtualNode {
	nodes := make([]virtualNode, 0, virtualNodeCount)
	for i := 0; i < virtualNodeCount; i++ {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%s#%d", name, i)))
		nodes = append(nodes, virtualNode{
			hash:  binary.BigEndian.Uint32(sum[:virtualNodeHashBytes]),
			owner: name,
			index: i,
		})
	}
	return nodes
}

// sortVirtualNodes orders points by (hash, owner, index) so that a hash
// collision resolves to the same owner in every process regardless of the
// order nodes were added in.
func sortVirtualNodes(nodes []virtualNode) {
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].hash != nodes[j].hash {
			return nodes[i].hash < nodes[j].hash
		}
		if nodes[i].owner != nodes[j].owner {
			return nodes[i].owner < nodes[j].owner
		}
		return nodes[i].index < nodes[j].index
	})
}

// Next returns the next scheduled node of a function, move is disable
func (c *SimpleCHGeneric) Next(name string, move bool) interface{} {
	// need to be called in a thread safe context
	hashKey := getHashKeyCRC32([]byte(name))
	c.insMutex.RLock()
	defer c.insMutex.RUnlock()
	if len(c.nodes) == 0 {
		return ""
	}
	i := sort.Search(len(c.nodes), func(i int) bool {
		return c.nodes[i].hash > hashKey
	})
	if i == len(c.nodes) {
		i = 0
	}
	return c.nodes[i].owner
}

// Add will add a node into hash ring
func (c *SimpleCHGeneric) Add(node interface{}, weight int) {
	name, ok := node.(string)
	if !ok {
		log.GetLogger().Errorf("unable to convert %T to string", node)
		return
	}
	c.insMutex.Lock()
	defer c.insMutex.Unlock()
	if _, exist := c.owners[name]; exist {
		return
	}
	c.owners[name] = struct{}{}
	c.nodes = append(c.nodes, buildVirtualNodes(name)...)
	sortVirtualNodes(c.nodes)
	log.GetLogger().Debugf("add node %s to hash ring, %d virtual nodes in total", name, len(c.nodes))
}

// Remove will remove a node from hash ring
func (c *SimpleCHGeneric) Remove(node interface{}) {
	name, assertOK := node.(string)
	if !assertOK {
		log.GetLogger().Errorf("unable to convert %T to string", node)
		return
	}
	c.insMutex.Lock()
	defer c.insMutex.Unlock()
	if _, exist := c.owners[name]; !exist {
		return
	}
	delete(c.owners, name)
	kept := c.nodes[:0]
	for _, n := range c.nodes {
		if n.owner != name {
			kept = append(kept, n)
		}
	}
	c.nodes = kept
	log.GetLogger().Infof("delete node %s from hash ring", name)
}

// RemoveAll will remove all nodes from hash ring
func (c *SimpleCHGeneric) RemoveAll() {
	c.insMutex.Lock()
	c.nodes = make([]virtualNode, 0, MaxInstanceSize*virtualNodeCount)
	c.owners = make(map[string]struct{}, defaultMapSize)
	c.insMutex.Unlock()
	return
}

// Reset will clean all anchor infos
func (c *SimpleCHGeneric) Reset() {
	return
}

// DeleteBalancer -
func (c *SimpleCHGeneric) DeleteBalancer(name string) {

}

type anchorInfo struct {
	instanceHash uint32
	instanceKey  string
}

// CHGeneric is the generic consistent hash
type CHGeneric struct {
	anchorPoint map[string]*anchorInfo
	instanceMap map[uint32]string
	hashPool    uint32Slice
	insMutex    sync.RWMutex
	anchorMutex sync.Mutex
}

// NewCHGeneric creates generic consistent hash
func NewCHGeneric() *CHGeneric {
	return &CHGeneric{
		hashPool:    make([]uint32, 0, MaxInstanceSize),
		instanceMap: make(map[uint32]string, defaultMapSize),
		anchorPoint: make(map[string]*anchorInfo, defaultMapSize),
	}
}

// Next returns the next scheduled node of a function
func (c *CHGeneric) Next(name string, move bool) interface{} {
	c.anchorMutex.Lock()
	anchor, exist := c.anchorPoint[name]
	if !exist {
		anchor = c.addAnchorPoint(name)
		c.anchorMutex.Unlock()
		return anchor.instanceKey
	}
	if move {
		c.moveAnchorPoint(name, anchor.instanceHash)
	}
	c.insMutex.RLock()
	_, exist = c.instanceMap[anchor.instanceHash]
	c.insMutex.RUnlock()
	// check if node still exists, no maxReqCount limitation
	if !exist {
		c.moveAnchorPoint(name, anchor.instanceHash)
	}
	c.anchorMutex.Unlock()
	return anchor.instanceKey
}

// Previous - returns the previous scheduled node of a function
func (c *CHGeneric) Previous(name string, move bool) interface{} {
	previous := c.getPreviousHashKey(getHashKeyCRC32([]byte(name)))
	if move {
		previous = c.getPreviousHashKey(previous)
	}
	c.insMutex.RLock()
	_, exist := c.instanceMap[previous]
	c.insMutex.RUnlock()
	if !exist {
		previous = c.getPreviousHashKey(previous)
	}
	return c.instanceMap[previous]
}

// Add will add a node into hash ring
func (c *CHGeneric) Add(node interface{}, weight int) {
	c.insMutex.Lock()
	defer c.insMutex.Unlock()
	name, ok := node.(string)
	if !ok {
		log.GetLogger().Errorf("unable to convert %T to string", node)
		return
	}
	hashKey := getHashKeyCRC32([]byte(name))
	_, exist := c.instanceMap[hashKey]
	if exist {
		return
	}
	c.instanceMap[hashKey] = name
	c.hashPool = append(c.hashPool, hashKey)
	sort.Sort(c.hashPool)
	log.GetLogger().Infof("add node %s, hashKey %d to hash ring, hashPool is %v", name, hashKey, c.hashPool)
}

// Remove will remove a node from hash ring
func (c *CHGeneric) Remove(node interface{}) {
	name, assertOK := node.(string)
	if !assertOK {
		log.GetLogger().Errorf("unable to convert %T to string", node)
		return
	}
	hashKey := getHashKeyCRC32([]byte(name))
	c.insMutex.Lock()
	delete(c.instanceMap, hashKey)
	for i, hash := range c.hashPool {
		if hash == hashKey {
			copy(c.hashPool[i:], c.hashPool[i+1:])
			c.hashPool[len(c.hashPool)-1] = 0
			c.hashPool = c.hashPool[:len(c.hashPool)-1]
			break
		}
	}
	log.GetLogger().Infof("delete node %s from hash ring", name)
	c.insMutex.Unlock()

}

// RemoveAll will remove all nodes from hash ring
func (c *CHGeneric) RemoveAll() {
	c.insMutex.Lock()
	c.hashPool = make([]uint32, 0, MaxInstanceSize)
	c.instanceMap = make(map[uint32]string, defaultMapSize)
	c.insMutex.Unlock()
	return
}

// Reset will clean all anchor infos
func (c *CHGeneric) Reset() {
	c.anchorMutex.Lock()
	c.anchorPoint = make(map[string]*anchorInfo, defaultMapSize)
	c.anchorMutex.Unlock()
	log.GetLogger().Infof("reset hash ring anchorPoint")
	return
}

// DeleteBalancer -
func (c *CHGeneric) DeleteBalancer(name string) {
	c.anchorMutex.Lock()
	defer c.anchorMutex.Unlock()
	delete(c.anchorPoint, name)
}

func (c *CHGeneric) addAnchorPoint(name string) *anchorInfo {
	// need to be called in a thread safe context
	hashKey := getHashKeyCRC32([]byte(name))
	c.insMutex.RLock()
	instanceHash := c.getNextHashKey(hashKey)
	c.insMutex.RUnlock()
	newAnchor := &anchorInfo{
		instanceHash: instanceHash,
		instanceKey:  c.instanceMap[instanceHash],
	}
	c.anchorPoint[name] = newAnchor
	log.GetLogger().Debugf("name %s hashKey %d", name, hashKey)
	return newAnchor
}

func (c *CHGeneric) moveAnchorPoint(name string, curHash uint32) {
	c.insMutex.Lock()
	instanceHash := c.getNextHashKey(curHash)
	c.anchorPoint[name].instanceHash = instanceHash
	c.anchorPoint[name].instanceKey = c.instanceMap[instanceHash]
	c.insMutex.Unlock()
}

func (c *CHGeneric) getNextHashKey(hashKey uint32) uint32 {
	// need to be called with insMutex locked
	if len(c.hashPool) == 0 {
		return 0
	}
	nextHashKey := c.hashPool[0]
	for _, v := range c.hashPool {
		if v > hashKey {
			nextHashKey = v
			break
		}
	}
	return nextHashKey
}

func (c *CHGeneric) getPreviousHashKey(hashKey uint32) uint32 {
	// need to be called with insMutex locked
	if len(c.hashPool) == 0 {
		return 0
	}
	hashLen := len(c.hashPool)
	previousHashKey := c.hashPool[hashLen-1]
	for i := hashLen - 1; i >= 0; i-- {
		if c.hashPool[i] < hashKey {
			previousHashKey = c.hashPool[i]
			break
		}
	}
	return previousHashKey
}

func getHashKeyCRC32(key []byte) uint32 {
	return crc32.ChecksumIEEE(key)
}
