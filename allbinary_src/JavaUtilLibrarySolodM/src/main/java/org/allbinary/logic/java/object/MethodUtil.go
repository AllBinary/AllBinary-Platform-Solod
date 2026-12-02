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
// jclass MethodUtil extends Object
var MethodUtil__sinit int64 = 0
func MethodUtil__clinit() int64 {
	if (MethodUtil__sinit != 0) {
		return 0
	}
	MethodUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MethodUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func MethodUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MethodUtil__initFields(this)
	return 0
	return 0
}
func MethodUtil__new_0() int64 {
	MethodUtil__clinit()
	var this int64 = jnew(jcid_MethodUtil, jsize_MethodUtil)
	_ = this
	MethodUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MethodUtil__s_viewAll_2__pOS(p_myClass int64, p_lineBreak int64) int64 {
	MethodUtil__clinit()
	var l_myClass int64 = p_myClass
	_ = l_myClass
	var l_lineBreak int64 = p_lineBreak
	_ = l_lineBreak
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_method int64 = jm_getMethods_0(l_myClass)
	_ = l_method
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_51c2b9e117e9, "Methods: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_lineBreak)
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67152 bool = true
		_ = jfirst_N67152
		for {
			if (!jfirst_N67152) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67152 = false
			if (!jt(jb((l_index < jr_alen(l_method))))) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(jm_getReturnType_0(jr_aget(l_method, l_index))))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fcc3d7489d15, " "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_method, l_index)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7b0f3af98374, "("))
			if (jexc != 0) {
				break
			}
			ParamsUtil__s_viewParams_1__hU(jm_getParameterTypes_0(jr_aget(l_method, l_index)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ba7404b76eea, ")"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_lineBreak)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_51c2b9e117e9 int64 = 0
var jls_fcc3d7489d15 int64 = 0
var jls_7b0f3af98374 int64 = 0
var jls_ba7404b76eea int64 = 0

