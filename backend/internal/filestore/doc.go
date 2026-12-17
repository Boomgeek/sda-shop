// Package filestore เก็บไฟล์ไว้ที่ Supabase Storage ผ่าน HTTP (adapter ฝั่งไฟล์)
//
// คนละเรื่องกับ package storage ที่คุยกับฐานข้อมูล: storage เก็บข้อมูลเป็นแถว filestore เก็บไฟล์
// ทั้งชั้นคือตัวต่อเลโก้ 1 ชิ้น: adapter.go มี port → Ports → Adapter → New
package filestore
