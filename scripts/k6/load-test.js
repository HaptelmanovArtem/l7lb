// Load test: 50 requests per second for 20 minutes.
// k6 on your laptop -> port-forward -> l7lb-client (your library) -> echo pods
//
// 1. In one terminal:  kubectl -n l7lb port-forward svc/l7lb-client 8080:80
// 2. In another:       k6 run scripts/k6/load-test.js
//
// Shorter run:         k6 run -e DURATION=1m scripts/k6/load-test.js
import http from 'k6/http';
import { check } from 'k6';

const TARGET = __ENV.TARGET || 'http://127.0.0.1:8080/test';

export const options = {
  scenarios: {
    steady: {
      // Starts a fixed number of requests per second, even if answers get slow.
      executor: 'constant-arrival-rate',
      rate: Number(__ENV.RATE || 50),
      timeUnit: '1s',
      duration: __ENV.DURATION || '20m',
      preAllocatedVUs: 10,
      maxVUs: 300,
    },
  },
  // k6 reports the run as failed if one of these isn't met.
  thresholds: {
    checks: ['rate>0.99'],
    http_req_duration: ['p(95)<200'],
    dropped_iterations: ['count==0'], // k6 really sent all the requests
  },
};

export default function () {
  const res = http.get(TARGET, { timeout: '5s' });
  check(res, {
    'answered by an echo pod': (r) => r.status === 200 && !!r.body && r.body.includes('Hostname:'),
  });
}
