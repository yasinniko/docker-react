import http from 'k6/http';
import { check } from 'k6';
export const options = {vus:10,duration:'30s',thresholds:{http_req_failed:['rate<0.01'],http_req_duration:['p(95)<200'],checks:['rate>0.99']}};
export default function(){const r=http.get((__ENV.BASE_URL||'http://127.0.0.1:8080')+'/api/info');check(r,{'status 200':r=>r.status===200,'service identity':r=>r.json('service')==='delivery-platform'});}
