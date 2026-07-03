import http from 'k6/http';
import { check } from 'k6';


export const options = {
  scenarios: {
    race_condition_test: {
      executor: 'per-vu-iterations',
      vus: 100,        
      iterations: 10,  
      maxDuration: '10s',
    },
  },
};


export default function () {
  const url = 'http://localhost:8080/products/a111/purchase'; 
  
  const payload = JSON.stringify({
    qty: 1, 
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };


  const res = http.post(url, payload, params);

  check(res, {
    'status is 202': (r) => r.status === 202,
  });
}