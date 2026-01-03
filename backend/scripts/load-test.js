import http from 'k6';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// 自定义指标
const errorRate = new Rate('errors');
const responseTime = new Trend('response_time');

// 测试配置
export const options = {
  scenarios: {
    // 场景1: 模拟100个用户持续10分钟
    constant_load: {
      executor: 'constant-arrival-rate',
      rate: 100, // 每秒100个请求
      timeUnit: '1s',
      duration: '10m',
      preAllocatedVUs: 50,
      maxVUs: 100,
      tags: { scenario: 'constant_load' },
    },
    
    // 场景2: 峰值测试 - 500 QPS
    peak_load: {
      executor: 'ramping-arrival-rate',
      startRate: 100,
      stages: [
        { duration: '2m', target: 200 },  // 2分钟内增加到200 QPS
        { duration: '2m', target: 500 },  // 2分钟内增加到500 QPS
        { duration: '5m', target: 500 },  // 保持500 QPS 5分钟
        { duration: '2m', target: 0 },    // 2分钟内降到0
      ],
      preAllocatedVUs: 100,
      maxVUs: 200,
      tags: { scenario: 'peak_load' },
    },
    
    // 场景3: 压力测试 - 1000 QPS
    stress_test: {
      executor: 'ramping-arrival-rate',
      startRate: 200,
      stages: [
        { duration: '3m', target: 500 },   // 3分钟内增加到500 QPS
        { duration: '3m', target: 1000 },  // 3分钟内增加到1000 QPS
        { duration: '5m', target: 1000 },  // 保持1000 QPS 5分钟
        { duration: '2m', target: 0 },     // 2分钟内降到0
      ],
      preAllocatedVUs: 200,
      maxVUs: 400,
      tags: { scenario: 'stress_test' },
    },
  },
  
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],  // 95%请求<500ms, 99%请求<1s
    http_req_failed: ['rate<0.01'],                   // 失败率<1%
    errors: ['rate<0.05'],                            // 错误率<5%
    response_time: ['p(95)<500', 'p(99)<1000'],       // 响应时间阈值
  },
};

// 测试数据
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const API_TOKEN = __ENV.API_TOKEN || '';

export default function () {
  // 随机选择测试端点
  const endpoints = [
    { method: 'GET', path: '/health' },
    { method: 'GET', path: '/api/menu' },
    { method: 'GET', path: '/api/product/1' },
  ];
  
  const selected = endpoints[Math.floor(Math.random() * endpoints.length)];
  
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${API_TOKEN}`,
    },
  };
  
  const res = http.request(
    selected.method, 
    `${BASE_URL}${selected.path}`, 
    null, 
    params
  );
  
  // 记录响应时间
  responseTime.add(res.timings.duration);
  
  // 检查响应
  const success = check(res, {
    'status is 200': (r) => r.status === 200,
    'response has data': (r) => r.json('data') !== undefined || r.status === 200,
    'response time < 500ms': (r) => r.timings.duration < 500,
  });
  
  // 记录错误
  if (!success) {
    errorRate.add(1);
    console.error(`Request failed: ${selected.method} ${selected.path} - Status: ${res.status}`);
  } else {
    errorRate.add(0);
  }
  
  sleep(1);
}

// 测试结束时收集摘要
export function handleSummary(data) {
  return {
    'loadtest-results.json': JSON.stringify(data, null, 2),
    stdout: `=== 负载测试摘要 ===
总请求数: ${data.metrics.http_reqs.values.count}
成功请求: ${data.metrics.http_reqs.values.rate * (1 - data.metrics.errors.values.rate)}
错误率: ${(data.metrics.errors.values.rate * 100).toFixed(2)}%
平均响应时间: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms
P95 响应时间: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms
P99 响应时间: ${data.metrics.http_req_duration.values['p(99)'].toFixed(2)}ms
最大虚拟用户: ${data.metrics.vus_max.values.value}
`,
  };
}
