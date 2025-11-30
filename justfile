default:
  just --list

skeleton day:
  go run ./scripts/skeleton -day {{day}}

run day part:
  cd ./day{{day}} && go run ./main.go -part {{part}} 
