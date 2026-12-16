func readLine(reader \*bufio.Reader) string {
for {
line, err := reader.ReadString('\n')
line = strings.TrimSpace(line)
if line != "" || err != nil {
return line
}
}
}
