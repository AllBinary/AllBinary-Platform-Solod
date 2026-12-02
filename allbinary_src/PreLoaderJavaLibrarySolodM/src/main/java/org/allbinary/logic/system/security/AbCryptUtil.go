//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2011 AllBinary 
// * 
// * By agreeing to this license you and any business entity you represent are 
// * legally bound to the AllBinary Open License Version 1 legal agreement. 
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from 
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
// * 
// * Created By: Travis Berthelot 
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.system.security
// jclass AbCryptUtil extends Object
// jfield AbCryptUtil streamUtil
var AbCryptUtil__sinit int64 = 0
var AbCryptUtil__sv_instance int64 = 0
func AbCryptUtil__sget_instance() int64 {
	AbCryptUtil__clinit()
	return AbCryptUtil__sv_instance
	return 0
}
func AbCryptUtil__sset_instance(v int64) int64 {
	AbCryptUtil__clinit()
	AbCryptUtil__sv_instance = v
	return v
	return 0
}
func AbCryptUtil__clinit() int64 {
	if (AbCryptUtil__sinit != 0) {
		return 0
	}
	AbCryptUtil__sinit = 1
	Object__clinit()
	AbCryptUtil__sv_instance = AbCryptUtil__new_0()
	return 0
	return 0
}
func AbCryptUtil__initFields(this int64) int64 {
	AbCryptUtil__uset_streamUtil(this, StreamUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbCryptUtil__s_getInstance_0() int64 {
	AbCryptUtil__clinit()
	return AbCryptUtil__sget_instance()
	return 0
	return 0
}
func AbCryptUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbCryptUtil__initFields(this)
	return 0
	return 0
}
func AbCryptUtil__new_0() int64 {
	AbCryptUtil__clinit()
	var this int64 = jnew(jcid_AbCryptUtil, jsize_AbCryptUtil)
	_ = this
	AbCryptUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbCryptUtil__m_decrypt_2__pOS(this int64, p_inputStream int64, p_key int64) int64 {
	var l_inputStream int64 = p_inputStream
	_ = l_inputStream
	var l_key int64 = p_key
	_ = l_key
	var l_outputStream int64 = 0
	_ = l_outputStream
	for {
		l_outputStream = jm_get_3__hOOA(AbCryptUtil__uget_streamUtil(this), l_inputStream, ByteArrayOutputStream__new_0(), jr_newArray(16384))
		if (jexc != 0) {
			break
		}
		var l_abCrypt int64 = AbCrypt__new_1(jgetf_DESEDE(KeySpecFactory__s_getInstance_0()))
		_ = l_abCrypt
		if (jexc != 0) {
			break
		}
		jm_init_1__hS(l_abCrypt, l_key)
		if (jexc != 0) {
			break
		}
		return jm_decrypt_1__hU(l_abCrypt, jm_toByteArray_0(l_outputStream))
		break
	}
	{
		var jsave_N68465 int64 = jexc
		_ = jsave_N68465
		jexc = 0
		jm_close_1__hO(AbCryptUtil__uget_streamUtil(this), l_outputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(AbCryptUtil__uget_streamUtil(this), l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N68465
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

