import sys
text = sys.stdin.buffer.readline().decode("utf-8").rstrip("\r\n")
print(len(text))
