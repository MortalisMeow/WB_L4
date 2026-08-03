#!/bin/bash

echo "=== mysort vs sort ==="

dd if=/dev/urandom bs=1 count=1000 2>/dev/null | base64 | head -100 > /tmp/test_input.txt

echo ""
echo "--- Generating test file: /tmp/test_input.txt (100 lines) ---"
head -5 /tmp/test_input.txt

echo ""
echo "--- Original sort ---"
time sort /tmp/test_input.txt > /tmp/original_sorted.txt
echo "Lines: $(wc -l < /tmp/original_sorted.txt)"

echo ""
echo "--- mysort (local) ---"
time ./mysort -file /tmp/test_input.txt > /tmp/mysort_sorted.txt
echo "Lines: $(wc -l < /tmp/mysort_sorted.txt)"

echo ""
echo "--- Comparing results ---"
if diff /tmp/original_sorted.txt /tmp/mysort_sorted.txt > /dev/null 2>&1; then
    echo "OK: outputs match"
else
    echo "FAIL: outputs differ"
    diff /tmp/original_sorted.txt /tmp/mysort_sorted.txt | head -20
fi

echo ""
echo "=== Distributed mode (3 servers, single machine) ==="
./mysort -port 49000 -peers ":49001,:49002" -file /tmp/test_input.txt > /tmp/distributed_sorted.txt 2>/dev/null &
sleep 1
./mysort -port 49001 > /dev/null 2>&1 &
./mysort -port 49002 > /dev/null 2>&1 &

wait

echo "Lines distributed: $(wc -l < /tmp/distributed_sorted.txt)"

if diff /tmp/original_sorted.txt /tmp/distributed_sorted.txt > /dev/null 2>&1; then
    echo "OK: distributed output matches sort"
else
    echo "FAIL: distributed output differs"
fi

rm -f /tmp/test_input.txt /tmp/original_sorted.txt /tmp/mysort_sorted.txt /tmp/distributed_sorted.txt