import http from 'k6/http';
import { check } from 'k6';

// 1. Konfigurasi Beban (Load Profile)
export const options = {
  scenarios: {
    race_condition_test: {
      executor: 'per-vu-iterations',
      vus: 100,        // 100 user virtual menyerang bersamaan
      iterations: 10,  // Setiap user akan nembak sebanyak 10 kali (Total 1000 request)
      maxDuration: '10s',
    },
  },
};

// 2. Fungsi Utama yang Dieksekusi Setiap User
export default function () {
  const url = 'http://localhost:8080/products/a111/purchase'; // Ganti dengan URL API Go kamu
  
  const payload = JSON.stringify({
    qty: 1, // Pakai ID yang sama untuk memicu race condition!
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  // Kirim request POST
  const res = http.post(url, payload, params);

  // Validasi apakah response-nya 200 OK
  check(res, {
    'status is 200': (r) => r.status === 200,
  });
}