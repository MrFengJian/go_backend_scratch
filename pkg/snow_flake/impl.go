package snow_flake

import (
	"backend_scratch/internal/constants"
	"backend_scratch/internal/errs"
	"errors"
	"sync"
	"time"
)

var once sync.Once

var impl *snowFlake

func init() {
	once.Do(func() {
		impl = &snowFlake{
			lastTimestamp: time.Now().UnixNano() / 1e6,
			machId:        constants.MachineId,
			index:         0,
		}
	})
}

func GenerateId() int64 {
	id, err := impl.generateId()
	if err != nil {
		panic(err)
	}
	return id
}

type snowFlake struct {
	lastTimestamp int64
	index         int16
	machId        int16
}

func (s *snowFlake) generateId() (int64, error) {
	curTimestamp := time.Now().UnixNano() / 1e6
	if curTimestamp == s.lastTimestamp {
		s.index++
		if s.index > 0xfff {
			s.index = 0xfff
			return -1, errors.New(errs.FailedToGenerateSnowFlakeId)
		}
	} else {
		s.index = 0
		s.lastTimestamp = curTimestamp
	}
	return (0x1ffffffffff&s.lastTimestamp)<<22 + int64(0xff<<10) + int64(0xfff&s.index), nil
}
