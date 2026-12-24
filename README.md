# Status Report
A simple monitoring solution for non-critical Workloads.  
Status Report is the solution to monitoring my homelab. It is geared to low overhead, long interval monitoring of basic components and metrics.  
It will be able to run agentless or with an agent.

## AI usage
AI is used for solving simple problems and asking questions.  
No Agent is working on the code directly or writing features.  

## Architecture
### Station
The central component saving all information and settings. It can remote into other machines or receive reports from agents.

### Database
Postgres is used for datastorage and accessed by the station.

## Monitoring (and development status)
* Ping (open)
* Disk usage (open)
* HTTP Status (open)
* Failed Systemd Units (open)
* DNF Update Status (open)

## How to build
```bash
go mod tidy
go run build
./status-report
```
