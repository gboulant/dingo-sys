test: unittest demotest

pkg.%:
	@make -C files $*
	@make -C stdout $*
	@make -C shell $*

demos.%:
	@make -C demos/d01.stdout2file $*
	@make -C demos/d02.shellcommands $*

unittest: pkg.test
demotest: demos.test

clean: pkg.clean demos.clean
	@rm -f *~
	@rm -f output.*
