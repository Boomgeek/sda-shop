// Package service เก็บ use case ของแต่ละเส้น API เช่น เช็กสถานะระบบ สมัครสมาชิก ดูคำสั่งซื้อ
// เรียกใช้ storage ผ่าน port (interface) เพื่อให้เขียน unit test ด้วยของปลอมได้
//
// ทั้งชั้นคือตัวต่อเลโก้ 1 ชิ้น: adapter.go มี port → Ports → Adapter → New
// ไฟล์อื่นแยกตามเรื่อง เก็บ public method (ตุ่ม) ที่ handler เอาไปเสียบเข้า port ของตัวเอง
package service
