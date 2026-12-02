// Generated Code Do Not Modify
// jpackage org.allbinary.logic.control.crypt
// jclass SuperCrypt extends Object
var SuperCrypt__sinit int64 = 0
var SuperCrypt__sv_KEYMAX int64 = 0
func SuperCrypt__sget_KEYMAX() int64 {
	SuperCrypt__clinit()
	return SuperCrypt__sv_KEYMAX
	return 0
}
func SuperCrypt__sset_KEYMAX(v int64) int64 {
	SuperCrypt__clinit()
	SuperCrypt__sv_KEYMAX = v
	return v
	return 0
}
func SuperCrypt__clinit() int64 {
	if (SuperCrypt__sinit != 0) {
		return 0
	}
	SuperCrypt__sinit = 1
	Object__clinit()
	SuperCrypt__sv_KEYMAX = 0
	return 0
	return 0
}
func SuperCrypt__initFields(this int64) int64 {
	return 0
	return 0
}
func SuperCrypt__init_1(this int64, p_key int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SuperCrypt__initFields(this)
	return 0
	return 0
}
func SuperCrypt__new_1(p_key int64) int64 {
	SuperCrypt__clinit()
	var this int64 = jnew(jcid_SuperCrypt, jsize_SuperCrypt)
	_ = this
	SuperCrypt__init_1(this, p_key)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SuperCrypt__m_encrypt_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	return 0
	return 0
	return 0
}
func SuperCrypt__m_decrypt_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	return 0
	return 0
	return 0
}

