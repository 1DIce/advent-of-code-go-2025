default:
  just --list

skeleton day:
  go run ./scripts/skeleton -day {{day}}

run day part:
  cd ./day{{day}} && go run ./main.go -part {{part}} 

test day part:
  cd ./day{{day}} && go test . -v -run Test_part{{part}}$



