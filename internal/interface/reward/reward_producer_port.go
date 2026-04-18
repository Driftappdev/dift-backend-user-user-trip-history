package port

import (
	"context"

	"dift_userinfo_go/user-trip-history/internal/model"
)

// RewardProducerPort เป็น outbound port สำหรับส่ง event ไปยังระบบ Reward
//
// Layer นี้เป็น business abstraction:
// - ไม่รู้จัก Kafka / Redpanda
// - ไม่รู้จัก topic
// - ไม่รู้จัก serialization (JSON/Protobuf)
//
// Infrastructure layer จะเป็นผู้ implement interface นี้
type RewardProducerPort interface {

	// SendTripCompleted ส่ง event เมื่อ trip เสร็จสมบูรณ์
	// ใช้โดย Command Service เท่านั้น
	SendTripCompleted(
		ctx context.Context,
		trip model.TripHistory,
	) error
}
