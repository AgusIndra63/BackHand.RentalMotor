
#Dashboard-Website
Aplikasi ini mencakup backend dan frontend untuk mengelola dan menampilkan data Rentalmotori. Backend dibangun menggunakan Go dengan framework Gin dan MySQL sebagai basis data. Frontend dibangun menggunakan React dengan Vite sebagai bundler.

## Prasyarat

Pastikan Anda telah menginstal perangkat lunak berikut di sistem Anda:

- [Go](https://golang.org/dl/) (versi 1.16 atau lebih baru)
- [MySQL](https://dev.mysql.com/downloads/mysql/)
- [Node.js](https://nodejs.org/en/) (versi 14 atau lebih baru)
- [npm](https://www.npmjs.com/get-npm) (biasanya disertakan dengan Node.js)
Setelah anda mengekstrak filenya open folder Dashboard-Website di visual studio code  
## Database

tambahkan database ke My Sql anda bisa mengimport file Rentalmotor.sql atau anda bisa menggunakan query ini

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";

SET NAMES utf8mb4;

CREATE DATABASE IF NOT EXISTS `Rentamotor` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
USE `Rentalmotor`;

CREATE TABLE `tblreservasionline` (
  `id` int(10) DEFAULT NULL,
  `stok` int(115) NOT NULL,
  `nama` varchar(100) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;


INSERT INTO `tblreservasionline` (`id`, `stok`, `nama`) VALUES
(3, 10, 'Honda Vario'),
(4, 5, 'Yamaha NMax'),
(5, 8, 'Suzuki Address'),
(6, 3, 'Kawasaki Ninja'),
(7, 12, 'Vespa Primavera'),
(8, 25, 'Beat'),
(1, 12, 'Scoopy'),
(2, 45, 'Suzuki MT-25'),
(2, 45, 'Suzuki MT-25');
COMMIT;

ALTER TABLE `tblreservasi online`
  ADD PRIMARY KEY (`id`);

ALTER TABLE `tblreservasi online`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=6;
COMMIT;


## Backend

pertama anda harus menjalankan golang terlebih dahulu dengan cara

```bash
  cd BackEnd
```
ini berfungsi untuk pindah direktori ke Backend
setelah itu anda bisa menjalankan golangnya dan pastikan anda sudah menginstall golang di komputer anda

```bash
  go run main.go
```

## InstallationFrontend

sebelum menjalankan react anda diharuskan untuk menginstall paket 
buka terminal baru
```bash
  cd Frontend
  npm install axios @mui/material @emotion/react @emotion/styled @mui/x-charts @mui/x-data-grid

```
    
## Running Tests

Untuk Menjalankan React

```bash
  npm run test
  npm run dev
```

