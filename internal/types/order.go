package types

import (
	"math/big"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

// Side represents buy or sell.
type Side uint8

const (
	SideBuy  Side = 1
	SideSell Side = 2
)

func (s Side) String() string {
	switch s {
	case SideBuy:
		return "BUY"
	case SideSell:
		return "SELL"
	default:
		return "UNKNOWN"
	}
}

// OrderStatus tracks the lifecycle of an order.
type OrderStatus uint8

const (
	OrderStatusPending  OrderStatus = 0
	OrderStatusMatched  OrderStatus = 1
	OrderStatusSettled  OrderStatus = 2
	OrderStatusCanceled OrderStatus = 3
)

// Order represents a trading order submitted by a trader.
type Order struct {
	ID        string   `json:"id"`
	Pair      string   `json:"pair"`
	Side      Side     `json:"side"`
	Price     *big.Int `json:"price"`
	Amount    *big.Int `json:"amount"`
	Trader    string   `json:"trader"`
	Nonce     uint64   `json:"nonce"`
	Signature []byte   `json:"signature,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// MatchedOrder represents two orders matched by the leader.
type MatchedOrder struct {
	ID        string    `json:"id"`
	BuyOrder  Order     `json:"buy_order"`
	SellOrder Order     `json:"sell_order"`
	Price     *big.Int  `json:"price"`
	Amount    *big.Int  `json:"amount"`
	MatchedAt time.Time `json:"matched_at"`
	MatchedBy peer.ID   `json:"matched_by"`
}
// build: commit 137 - 1776778989893327000
// build: commit 138 - 1776778989922277000
// build: commit 139 - 1776778989950601000
// build: commit 140 - 1776778989980458000
// build: commit 141 - 1776778990009787000
// build: commit 142 - 1776778990038715000
// build: commit 143 - 1776778990071831000
// build: commit 144 - 1776778990100209000
// build: commit 145 - 1776778990127981000
// build: commit 146 - 1776778990161048000
// build: commit 147 - 1776778990189974000
// build: commit 148 - 1776778990218791000
// build: commit 149 - 1776778990250742000
// build: commit 150 - 1776778990278669000
// build: commit 151 - 1776778990307023000
// build: commit 152 - 1776778990337121000
// build: commit 153 - 1776778990365297000
// build: commit 154 - 1776778990393003000
// build: commit 155 - 1776778990420880000
// build: commit 156 - 1776778990448984000
// build: commit 157 - 1776778990476829000
// build: commit 158 - 1776778990504882000
// build: commit 159 - 1776778990536068000
// build: commit 160 - 1776778990565375000
// build: commit 161 - 1776778990593820000
// build: commit 162 - 1776778990622728000
// build: commit 163 - 1776778990650983000
// build: commit 164 - 1776778990678687000
// build: commit 165 - 1776778990706765000
// build: commit 166 - 1776778990734918000
// build: commit 167 - 1776778990763025000
// build: commit 168 - 1776778990794960000
// build: commit 169 - 1776778990822927000
// build: commit 170 - 1776778990850598000
// build: commit 171 - 1776778990878376000
// build: commit 172 - 1776778990906096000
// build: commit 173 - 1776778990933770000
// build: commit 174 - 1776778990961461000
// build: commit 175 - 1776778990992997000
// build: commit 176 - 1776778991022240000
// build: commit 177 - 1776778991051418000
// build: commit 178 - 1776778991079296000
// build: commit 179 - 1776778991108874000
// build: commit 180 - 1776778991137939000
// build: commit 181 - 1776778991166530000
// build: commit 182 - 1776778991194689000
// build: commit 183 - 1776778991222593000
// build: commit 184 - 1776778991255838000
// build: commit 185 - 1776778991283546000
// build: commit 186 - 1776778991313823000
// build: commit 187 - 1776778991341694000
// build: commit 188 - 1776778991369847000
// build: commit 189 - 1776778991398027000
// build: commit 190 - 1776778991425971000
// build: commit 191 - 1776778991457123000
// build: commit 192 - 1776778991485010000
// build: commit 193 - 1776778991513532000
// build: commit 194 - 1776778991542643000
// build: commit 195 - 1776778991571596000
// build: commit 196 - 1776778991599557000
// build: commit 197 - 1776778991627687000
// build: commit 198 - 1776778991658178000
// build: commit 199 - 1776778991686040000
// build: commit 200 - 1776778991714070000
// build: commit 201 - 1776778991742167000
// build: commit 202 - 1776778991769810000
// build: commit 203 - 1776778991797695000
// build: commit 204 - 1776778991826006000
// build: commit 205 - 1776778991856109000
// build: commit 206 - 1776778991883746000
// build: commit 207 - 1776778991912880000
// build: commit 208 - 1776778991940637000
// build: commit 209 - 1776778991968403000
// build: commit 210 - 1776778991996464000
// build: commit 211 - 1776778992024034000
// build: commit 212 - 1776778992051832000
// build: commit 213 - 1776778992079299000
// build: commit 214 - 1776778992107137000
// build: commit 215 - 1776778992134225000
// build: commit 216 - 1776778992167241000
// build: commit 217 - 1776778992207514000
// build: commit 218 - 1776778992374484000
// build: commit 219 - 1776778992430635000
// build: commit 220 - 1776778992464255000
// build: commit 221 - 1776778992494726000
// build: commit 222 - 1776778992534975000
// build: commit 223 - 1776778992566801000
// build: commit 224 - 1776778992599961000
// build: commit 225 - 1776778992634441000
// build: commit 226 - 1776778992666281000
// build: commit 227 - 1776778992696182000
// build: commit 228 - 1776778992725755000
// build: commit 229 - 1776778992754677000
// build: commit 230 - 1776778992782521000
// build: commit 231 - 1776778992810757000
// build: commit 232 - 1776778992841940000
// build: commit 233 - 1776778992872717000
// build: commit 234 - 1776778992904535000
// build: commit 235 - 1776778992932482000
// build: commit 236 - 1776778992961824000
// build: commit 237 - 1776778992999730000
// build: commit 238 - 1776778993030350000
// build: commit 239 - 1776778993059178000
// build: commit 240 - 1776778993087044000
// build: commit 241 - 1776778993117022000
// build: commit 242 - 1776778993145805000
// build: commit 243 - 1776778993179645000
// build: commit 244 - 1776778993209840000
// build: commit 245 - 1776778993241844000
// build: commit 246 - 1776778993272650000
