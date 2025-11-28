test: unittest demotest

pkg.%:
	@make -C files $*
	@make -C stdout $*

unittest: pkg.test

demotest:
	@make -C demos/d01.stdout2file test

clean: pkg.clean
	@make -C demos/d01.stdout2file clean
	@rm -f *~
	@rm -f output.*
