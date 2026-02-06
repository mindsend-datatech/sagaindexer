package repository

import (
	"testing"
	"time"

	"sagaindexer/services/tracker/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckpointRepository_SaveAndGet(t *testing.T) {
	db, err := Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckpointRepository(db)
	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	now := time.Now().Truncate(time.Second)

	cp := &domain.Checkpoint{
		PoolAddress: pool,
		BlockNumber: 18000000,
		UpdatedAt:   now,
	}

	err = repo.Save(cp)
	require.NoError(t, err)

	got, err := repo.Get(pool)
	require.NoError(t, err)

	assert.Equal(t, pool, got.PoolAddress)
	assert.Equal(t, uint64(18000000), got.BlockNumber)
	assert.Equal(t, now.UTC(), got.UpdatedAt.UTC())
}

func TestCheckpointRepository_GetNotFound(t *testing.T) {
	db, err := Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckpointRepository(db)
	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	_, err = repo.Get(pool)
	assert.ErrorIs(t, err, ErrCheckpointNotFound)
}

func TestCheckpointRepository_SaveUpdatesExisting(t *testing.T) {
	db, err := Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckpointRepository(db)
	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Save initial checkpoint
	cp1 := &domain.Checkpoint{
		PoolAddress: pool,
		BlockNumber: 18000000,
		UpdatedAt:   time.Now(),
	}
	require.NoError(t, repo.Save(cp1))

	// Update to new block
	cp2 := &domain.Checkpoint{
		PoolAddress: pool,
		BlockNumber: 18000012,
		UpdatedAt:   time.Now(),
	}
	require.NoError(t, repo.Save(cp2))

	got, err := repo.Get(pool)
	require.NoError(t, err)
	assert.Equal(t, uint64(18000012), got.BlockNumber)
}

func TestCheckpointRepository_GetAll(t *testing.T) {
	db, err := Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckpointRepository(db)

	pools := []common.Address{
		common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640"),
	}

	for i, pool := range pools {
		cp := &domain.Checkpoint{
			PoolAddress: pool,
			BlockNumber: uint64(18000000 + i*12),
			UpdatedAt:   time.Now(),
		}
		require.NoError(t, repo.Save(cp))
	}

	checkpoints, err := repo.GetAll()
	require.NoError(t, err)
	assert.Len(t, checkpoints, 2)
}

func TestCheckpointRepository_GetAllEmpty(t *testing.T) {
	db, err := Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckpointRepository(db)

	checkpoints, err := repo.GetAll()
	require.NoError(t, err)
	assert.Empty(t, checkpoints)
}
