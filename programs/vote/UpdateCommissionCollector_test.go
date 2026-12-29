package vote

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRoundTrip_UpdateCommissionCollector(t *testing.T) {
	inst := NewUpdateCommissionCollectorInstruction(CommissionKindBlockRevenue, pubkeyOf(1), pubkeyOf(2), pubkeyOf(3))
	data, err := encodeInst(inst)
	require.NoError(t, err)

	// Bytes from update_commission_collector in solana-vote-interface v11.0.0
	// (anza-xyz/solana-sdk, vote-interface/src/instruction.rs).
	expected := concat(u32LE(Instruction_UpdateCommissionCollector), u32LE(uint32(CommissionKindBlockRevenue)))
	require.Equal(t, expected, data)

	decoded, err := DecodeInstruction(nil, data)
	require.NoError(t, err)
	u := decoded.Impl.(*UpdateCommissionCollector)
	require.Equal(t, CommissionKindBlockRevenue, *u.Kind)
}

func TestRoundTrip_UpdateCommissionBps(t *testing.T) {
	inst := NewUpdateCommissionBpsInstruction(500, CommissionKindBlockRevenue, pubkeyOf(1), pubkeyOf(2))
	data, err := encodeInst(inst)
	require.NoError(t, err)

	// Bytes from update_commission_bps in solana-vote-interface v11.0.0
	// (anza-xyz/solana-sdk, vote-interface/src/instruction.rs).
	expected := concat(u32LE(Instruction_UpdateCommissionBps), []byte{0xf4, 0x01}, u32LE(uint32(CommissionKindBlockRevenue)))
	require.Equal(t, expected, data)

	decoded, err := DecodeInstruction(nil, data)
	require.NoError(t, err)
	u := decoded.Impl.(*UpdateCommissionBps)
	require.Equal(t, uint16(500), *u.CommissionBps)
	require.Equal(t, CommissionKindBlockRevenue, *u.Kind)
}

func TestDecode_InvalidCommissionKind(t *testing.T) {
	collector := u32LE(Instruction_UpdateCommissionCollector)
	bps := concat(u32LE(Instruction_UpdateCommissionBps), []byte{0xf4, 0x01})

	// The vote program rejects a short tag and an unknown variant.
	for name, data := range map[string][]byte{
		"collector, 1-byte kind": concat(collector, []byte{1}),
		"collector, 3-byte kind": concat(collector, []byte{1, 0, 0}),
		"collector, kind 2":      concat(collector, u32LE(2)),
		"collector, kind 256":    concat(collector, u32LE(256)),
		"bps, 1-byte kind":       concat(bps, []byte{1}),
		"bps, 3-byte kind":       concat(bps, []byte{1, 0, 0}),
		"bps, kind 2":            concat(bps, u32LE(2)),
		"bps, kind 256":          concat(bps, u32LE(256)),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeInstruction(nil, data)
			require.Error(t, err)
		})
	}
}

func TestRoundTrip_DepositDelegatorRewards(t *testing.T) {
	inst := NewDepositDelegatorRewardsInstruction(5_000_000, pubkeyOf(1), pubkeyOf(2))
	data, err := encodeInst(inst)
	require.NoError(t, err)
	require.Equal(t, u32LE(Instruction_DepositDelegatorRewards), data[:4])

	expected := concat(u32LE(Instruction_DepositDelegatorRewards), u64LE(5_000_000))
	require.Equal(t, expected, data)

	decoded, err := DecodeInstruction(nil, data)
	require.NoError(t, err)
	d := decoded.Impl.(*DepositDelegatorRewards)
	require.Equal(t, uint64(5_000_000), *d.Deposit)
}
