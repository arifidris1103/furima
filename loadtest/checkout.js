// k6 load test for checkout through Envoy (week 5). Run it with `make load`.
//
// Each iteration lists an item as bob and buys it as alice, so every
// iteration is one complete PlaceOrder. Watch Jaeger and Prometheus while
// it runs, then put the numbers in the README's results table.
//
// Needs .furima/tokens.json from `make tokens`.
import grpc from 'k6/net/grpc';
import { check } from 'k6';

export const options = {
  scenarios: {
    checkout: {
      executor: 'constant-arrival-rate',
      rate: 20, // purchases per second
      timeUnit: '1s',
      duration: '1m',
      preAllocatedVUs: 20,
      maxVUs: 100,
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    grpc_req_duration: ['p(99)<500'], // milliseconds
  },
};

const tokens = JSON.parse(open('../.furima/tokens.json'));
const client = new grpc.Client();
client.load(['../proto'], 'furima/listing/v1/listing.proto', 'furima/order/v1/order.proto');

export default function () {
  if (__ITER === 0) {
    client.connect(__ENV.ADDR || 'localhost:8080', { plaintext: true });
  }

  // TODO(week 5):
  // 1. CreateListing as bob:
  //    client.invoke('furima.listing.v1.ListingService/CreateListing', {...},
  //      { metadata: { authorization: `Bearer ${tokens.bob}` } })
  // 2. PlaceOrder as alice with a fresh idempotency key
  //    (metadata: authorization and 'idempotency-key').
  // 3. check() that the status is grpc.StatusOK and the order is PENDING_PAYMENT.
  const res = client.invoke('furima.listing.v1.ListingService/ListListings', { page_size: 1 }, {
    metadata: { authorization: `Bearer ${tokens.alice}` },
  });
  check(res, { 'ListListings is OK': (r) => r && r.status === grpc.StatusOK });
}
