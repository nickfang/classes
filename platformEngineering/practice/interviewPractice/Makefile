blah: blah.o
	echo "target blah"
	cc blah.o -o blah

blah.o: blah.c
	echo "target blah.o"
	cc -c blah.c -o blah.o

blah.c:
	echo "target blah.c"
	echo "int main() { return 0; }" > blah.c

