# 测试用例验证

# 测试1: 默认读取（需要section和key）
echo "=== 测试1: 默认读取 ==="
./readini -f test_performance.ini -s Database -k host

# 测试2: 默认读取缺少参数
echo -e "\n=== 测试2: 默认读取缺少参数 ==="
./readini -f test_performance.ini -s Database

# 测试3: 显式读取（对比测试）
echo -e "\n=== 测试3: 显式读取 ==="
./readini -f test_performance.ini -r -s Database -k host

# 测试4: 写入测试
echo -e "\n=== 测试4: 写入测试 ==="
./readini -f test_performance.ini -w -s Database -k host -v "newhost.local"

# 测试5: 验证写入结果
echo -e "\n=== 测试5: 验证写入结果 ==="
./readini -f test_performance.ini -s Database -k host