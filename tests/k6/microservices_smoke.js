import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 3,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<750'],
    checks: ['rate>0.99'],
  },
};

const baseUrl = 'http://localhost:8080';

export default function () {
  const products = http.get(`${baseUrl}/api/catalog/products`);
  check(products, {
    'products status is 200': (r) => r.status === 200,
    'products response is not empty': (r) => r.json().length > 0,
  });

  const search = http.get(`${baseUrl}/api/catalog/search?q=keyboard`);
  check(search, {
    'search status is 200': (r) => r.status === 200,
  });

  const inventory = http.get(`${baseUrl}/api/inventory/SKU-001`);
  check(inventory, {
    'inventory status is 200': (r) => r.status === 200,
    'inventory has quantity': (r) => r.json('quantity') >= 0,
  });

  sleep(1);
}
