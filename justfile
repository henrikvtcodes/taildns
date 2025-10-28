
dev:
  go build
  ./taildns -l "[::]:5300" -l "127.0.0.1:5300" -r "unicycl.ing"

dev-test:
  q @127.0.0.1:5300 AAAA valcour.ts.unicycl.ing
