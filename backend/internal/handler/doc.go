// Package handler แปลง HTTP request ของ Fiber เป็นการเรียก service แล้วตอบเป็น JSON
// (adapter ฝั่ง HTTP) ตามแบบใน Bruno collection
//
// ทั้งชั้นคือตัวต่อเลโก้ 1 ชิ้น: adapter.go มี port → Ports → Adapter → New
// ไฟล์อื่นแยกตามเรื่อง เก็บ public method (ตุ่ม) ที่ router เอาไปผูกกับ route
package handler
