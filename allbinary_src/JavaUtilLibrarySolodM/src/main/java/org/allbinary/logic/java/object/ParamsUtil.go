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
// jpackage org.allbinary.logic.java.anyType
// jclass ParamsUtil extends Object
var ParamsUtil__sinit int64 = 0
func ParamsUtil__clinit() int64 {
	if (ParamsUtil__sinit != 0) {
		return 0
	}
	ParamsUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ParamsUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ParamsUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ParamsUtil__initFields(this)
	return 0
	return 0
}
func ParamsUtil__new_0() int64 {
	ParamsUtil__clinit()
	var this int64 = jnew(jcid_ParamsUtil, jsize_ParamsUtil)
	_ = this
	ParamsUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ParamsUtil__s_viewParams_1__pA(p_params int64) int64 {
	ParamsUtil__clinit()
	var l_params int64 = p_params
	_ = l_params
	if jt(jb((l_params != 0))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N66550 bool = true
			_ = jfirst_N66550
			for {
				if (!jfirst_N66550) {
					l_index = ji((l_index + 1))
				}
				jfirst_N66550 = false
				if (!jt(jb((l_index < jr_alen(l_params))))) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fcc3d7489d15, " "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_params, l_index)))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		return jm_toString_0(l_stringBuffer)
	} else {
		return jr_literal(&jls_1a247f35143b, "Params Null")
	}
	return 0
	return 0
}
var jls_fcc3d7489d15 int64 = 0
var jls_1a247f35143b int64 = 0

