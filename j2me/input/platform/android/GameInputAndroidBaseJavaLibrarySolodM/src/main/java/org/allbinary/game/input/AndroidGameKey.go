// Generated Code Do Not Modify
// jpackage org.allbinary.game.input
// jclass AndroidGameKey extends Input
var AndroidGameKey__sinit int64 = 0
func AndroidGameKey__clinit() int64 {
	if (AndroidGameKey__sinit != 0) {
		return 0
	}
	AndroidGameKey__sinit = 1
	Input__clinit()
	return 0
	return 0
}
func AndroidGameKey__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidGameKey__init_2(this int64, p_keyCode int64, p_name int64) int64 {
	var l_keyCode int64 = p_keyCode
	_ = l_keyCode
	var l_name int64 = p_name
	_ = l_name
	Input__init_2(this, l_keyCode, l_name)
	if (jexc != 0) {
		return 0
	}
	AndroidGameKey__initFields(this)
	var l_inputFactory int64 = InputFactory__s_getInstance_0()
	_ = l_inputFactory
	if (jexc != 0) {
		return 0
	}
	jr_aset(jgetf_inputIntegerArray(l_inputFactory), jm_getId_0(this), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidGameKey__new_2(p_keyCode int64, p_name int64) int64 {
	AndroidGameKey__clinit()
	var this int64 = jnew(jcid_AndroidGameKey, jsize_AndroidGameKey)
	_ = this
	AndroidGameKey__init_2(this, p_keyCode, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidGameKey__m_toString_0(this int64) int64 {
	return jr_concat(jr_literal(&jls_3765e3787773, "AndroidGameKey: "), Input__m_toString_0(this))
	return 0
	return 0
}
func AndroidGameKey__s_getString_1__pI(p_keyCode int64) int64 {
	AndroidGameKey__clinit()
	var l_keyCode int64 = p_keyCode
	_ = l_keyCode
	var l_input int64 = jm_getInstanceById_1__hI(InputFactory__s_getInstance_0(), l_keyCode)
	_ = l_input
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_input != 0))) {
		return jm_getName_0(l_input)
	} else {
		return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	}
	return 0
	return 0
}
var jls_3765e3787773 int64 = 0

