# Zyn Agent

Agent chạy trên từng máy được quản lý, cứ mỗi khoảng thời gian lại thu thập thông tin máy và mức sử dụng tài nguyên.

> **Đang viết lại.** Nhánh này thay agent cũ (ZExporter) bằng bản mới dùng [gopsutil](https://github.com/shirou/gopsutil).
> Hiện tại agent chỉ **in kết quả ra console**, chưa gửi về Zyn Server. Bản cũ vẫn còn nguyên trên nhánh `main`.

## Chạy thử

Cần [Go](https://go.dev/dl/) 1.27.3 trở lên.

```bash
go run ./cmd/zyn
```

Agent lấy mẫu mỗi 5 giây (đang cố định trong code); mẫu đầu tiên xuất hiện sau 5 giây. Nhấn Ctrl+C (hoặc gửi `SIGTERM`)
để dừng.

## Agent thu thập gì

Mỗi lần lấy mẫu, `hostInfo` và `metricInfo` chạy song song, rồi được gom lại thành một `Machine`.

### Thông tin máy (`Host`)

Những giá trị gần như không đổi giữa các lần lấy mẫu.

| Trường           | Ví dụ                                  | Đơn vị       | Lấy từ gopsutil                   |
| ------------------ | ---------------------------------------- | --------------- | ----------------------------------- |
| `Hostname`       | `debian-1`                             |                 | `host.Info().Hostname`            |
| `OSName`         | `debian`, `Microsoft Windows 11 Pro` |                 | `host.Info().Platform`            |
| `OSVersion`      | `13`, `24H2`                         |                 | `host.Info().PlatformVersion`     |
| `OSArchitecture` | `x86_64`                               |                 | `host.Info().KernelArch`          |
| `CPUName`        | `13th Gen Intel(R) Core(TM) i5-1334U`  |                 | `cpu.Info()[0].ModelName`         |
| `CPUCores`       | `12`                                   | số nhân logic | `cpu.Counts(true)`                |
| `MemoryTotal`    | `16890322944`                          | byte            | `mem.VirtualMemory().Total`       |
| `DiskTotal`      | `429496725504`                         | byte            | `disk.Usage(ổ hệ thống).Total` |

### Mức sử dụng (`Metric`)

| Trường        | Ví dụ         | Đơn vị | Cách đo                                                                         |
| --------------- | --------------- | --------- | --------------------------------------------------------------------------------- |
| `CPUUsage`    | `18.83`       | %, 0–100 | CPU bận trung bình của cả máy trong 1 giây đo (`cpu.Percent(1s, false)`) |
| `MemoryUsage` | `85`          | %         | RAM đã dùng so với tổng (`mem.VirtualMemory().UsedPercent`)                |
| `DiskUsage`   | `79.94`       | %         | Dung lượng đã dùng của ổ hệ thống (`disk.Usage().UsedPercent`)         |
| `DiskFree`    | `86146965504` | byte      | Dung lượng còn trống của ổ hệ thống (`disk.Usage().Free`)               |

**Ổ hệ thống** là `/` trên Linux và macOS, và ổ trong biến môi trường `SystemDrive` (thường là `C:\`) trên Windows.
Agent chỉ đo **một** ổ này, không đo các ổ hay phân vùng khác.

### Tiến trình (`Process`)

`Machine.Process` có kiểu `[]process.Process`, dùng thẳng struct
[`process.Process`](https://pkg.go.dev/github.com/shirou/gopsutil/v4/process#Process) của gopsutil thay vì tự định nghĩa.
Struct này chỉ có field `Pid`; các thông tin khác được đọc qua method:

| Thông tin | Method | Kiểu trả về |
|---|---|---|
| PID | field `Pid` | `int32` |
| Tên | `Name()` | `string` |
| Người dùng | `Username()` | `string` |
| PID cha | `Ppid()` | `int32` |
| Trạng thái | `Status()` | `[]string` |
| CPU | `CPUPercent()` | `float64`, trung bình từ lúc tiến trình khởi động |
| Bộ nhớ | `MemoryInfo().RSS` | byte |

Mỗi method gọi xuống hệ điều hành và có thể trả lỗi riêng, thường là do thiếu quyền với tiến trình hệ thống. Chạy agent
bằng Administrator hoặc root để đọc được nhiều tiến trình hơn.

### Chưa làm

| Trường            | Trạng thái                                                           |
| ------------------- | ---------------------------------------------------------------------- |
| `Machine.ID`      | Đang cố định là `"123"`, chưa có định danh thiết bị thật |
| `Machine.Process` | Đã khai báo nhưng `collector` chưa điền, hiện luôn rỗng        |
| Mạng               | Chưa thu thập                                                        |
| Gửi về Zyn Server | Chưa có, chỉ in ra console                                          |
