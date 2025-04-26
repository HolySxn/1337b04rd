package service

import (
	"math/rand/v2"
	"sync"
)

type CharacterPickerImpl struct {
	ids     []int
	current int
	maxID   int
	mu      sync.Mutex
}

func NewCharacterPicker(maxID int) *CharacterPickerImpl {
	ids := make([]int, maxID)
	for i := 1; i <= maxID; i++ {
		ids[i] = i + 1
	}
	rand.Shuffle(maxID, func(i int, j int) {
		ids[i], ids[j] = ids[j], ids[i]
	})
	return &CharacterPickerImpl{
		ids:     ids,
		current: 1,
		maxID:   maxID,
		mu:      sync.Mutex{},
	}
}

func (c *CharacterPickerImpl) GetNextID() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.current > c.maxID {
		rand.Shuffle(c.maxID, func(i int, j int) {
			c.ids[i], c.ids[j] = c.ids[j], c.ids[i]
		})
		c.current = 1
	}

	id := c.ids[c.current]
	c.current++
	return id
}
