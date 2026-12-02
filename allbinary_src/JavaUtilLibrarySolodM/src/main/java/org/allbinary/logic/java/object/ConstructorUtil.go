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
// jclass ConstructorUtil extends Object
var ConstructorUtil__sinit int64 = 0
func ConstructorUtil__clinit() int64 {
	if (ConstructorUtil__sinit != 0) {
		return 0
	}
	ConstructorUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ConstructorUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ConstructorUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ConstructorUtil__initFields(this)
	return 0
	return 0
}
func ConstructorUtil__new_0() int64 {
	ConstructorUtil__clinit()
	var this int64 = jnew(jcid_ConstructorUtil, jsize_ConstructorUtil)
	_ = this
	ConstructorUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ConstructorUtil__s_viewAll_2__pOS(p_myClass int64, p_lineBreak int64) int64 {
	ConstructorUtil__clinit()
	var l_myClass int64 = p_myClass
	_ = l_myClass
	var l_lineBreak int64 = p_lineBreak
	_ = l_lineBreak
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_constructor int64 = jm_getConstructors_0(l_myClass)
	_ = l_constructor
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_af27429a370a, "Constructors: "))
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
		var jfirst_N66843 bool = true
		_ = jfirst_N66843
		for {
			if (!jfirst_N66843) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66843 = false
			if (!jt(jb((l_index < jr_alen(l_constructor))))) {
				break
			}
			jm_append_1__hU(l_stringBuffer, ConstructorUtil__s_view_2__hOS(jr_aget(l_constructor, l_index), l_lineBreak))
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
func ConstructorUtil__s_view_2__pOS(p_constructor int64, p_lineBreak int64) int64 {
	ConstructorUtil__clinit()
	var l_constructor int64 = p_constructor
	_ = l_constructor
	var l_lineBreak int64 = p_lineBreak
	_ = l_lineBreak
	if jt(jb((l_constructor != 0))) {
		var l_commonSeps int64 = CommonSeps__s_getInstance_0()
		_ = l_commonSeps
		if (jexc != 0) {
			return 0
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(l_constructor))
		if (jexc != 0) {
			return 0
		}
		var l_classes int64 = jm_getParameterTypes_0(l_constructor)
		_ = l_classes
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N67322 bool = true
			_ = jfirst_N67322
			for {
				if (!jfirst_N67322) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67322 = false
				if (!jt(jb((l_index < jr_alen(l_classes))))) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_SPACE(l_commonSeps))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_classes, l_index)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_COLON(l_commonSeps))
				if (jexc != 0) {
					break
				}
				jm_appendint_1__hI(l_stringBuffer, l_index)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_lineBreak)
		if (jexc != 0) {
			return 0
		}
		return jm_toString_0(l_stringBuffer)
	} else {
		return jr_literal(&jls_08707a3860f5, "Constructor Null")
	}
	return 0
	return 0
}
var jls_af27429a370a int64 = 0
var jls_08707a3860f5 int64 = 0

