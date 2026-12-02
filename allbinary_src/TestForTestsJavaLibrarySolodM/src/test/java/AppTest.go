// Generated Code Do Not Modify
// jclass AppTest extends Object
var AppTest__sinit int64 = 0
func AppTest__clinit() int64 {
	if (AppTest__sinit != 0) {
		return 0
	}
	AppTest__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AppTest__initFields(this int64) int64 {
	return 0
	return 0
}
func AppTest__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AppTest__initFields(this)
	return 0
}
func AppTest__new_0() int64 {
	AppTest__clinit()
	var this int64 = jnew(jcid_AppTest, jsize_AppTest)
	_ = this
	AppTest__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AppTest__m_testAddition_0(this int64) int64 {
	Assertions__s_assertEquals_2__hII(2, ji((jr_ival(1) + 1)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AppTest__m_testStringEquality_0(this int64) int64 {
	var l_expected int64 = jr_literal(&jls_cf3672b6a37d, "Hello World!")
	_ = l_expected
	var l_actual int64 = jr_literal(&jls_cf3672b6a37d, "Hello World!")
	_ = l_actual
	Assertions__s_assertEquals_2__hSS(l_expected, l_actual)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AppTest__m_testBooleanAssertions_0(this int64) int64 {
	Assertions__s_assertTrue_1__hZ(1)
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertFalse_1__hZ(0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_cf3672b6a37d int64 = 0

