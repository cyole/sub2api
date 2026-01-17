package schema

import (
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// PaymentTransaction holds the schema definition for the PaymentTransaction entity.
type PaymentTransaction struct {
	ent.Schema
}

func (PaymentTransaction) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "payment_transactions"},
	}
}

func (PaymentTransaction) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.TimeMixin{},
	}
}

func (PaymentTransaction) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("order_id"),
		field.String("trade_no").
			MaxLen(64).
			NotEmpty(), // 支付宝交易号
		field.String("out_trade_no").
			MaxLen(64).
			NotEmpty(), // 商户订单号
		field.Float("amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.String("status").
			MaxLen(20).
			Default("pending"), // pending/success/failed
		field.JSON("notify_data", map[string]interface{}{}).
			Optional().
			SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.Time("notified_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (PaymentTransaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("order", Order.Type).
			Ref("payment_transactions").
			Field("order_id").
			Unique().
			Required(),
	}
}

func (PaymentTransaction) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("order_id"),
		index.Fields("trade_no"),
		index.Fields("out_trade_no"),
		index.Fields("status"),
	}
}
