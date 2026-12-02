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
// jpackage org.allbinary.logic.java.anyType.clazz
// jclass ClassUtil extends Object
var ClassUtil__sinit int64 = 0
func ClassUtil__clinit() int64 {
	if (ClassUtil__sinit != 0) {
		return 0
	}
	ClassUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ClassUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ClassUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ClassUtil__initFields(this)
	return 0
	return 0
}
func ClassUtil__new_0() int64 {
	ClassUtil__clinit()
	var this int64 = jnew(jcid_ClassUtil, jsize_ClassUtil)
	_ = this
	ClassUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ClassUtil__s_viewAll_2__pOS(p_anyType int64, p_lineBreak int64) int64 {
	ClassUtil__clinit()
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_lineBreak int64 = p_lineBreak
	_ = l_lineBreak
	if jt(jb((l_anyType != 0))) {
		return ClassUtil__s_viewAll_2__hUS(jr_classNameOf(l_anyType), l_lineBreak)
	} else {
		return jr_literal(&jls_7183f426f565, "Object Null")
	}
	return 0
	return 0
}
func ClassUtil__s_viewAll_2__pOS(p_myClass int64, p_lineBreak int64) int64 {
	ClassUtil__clinit()
	var l_myClass int64 = p_myClass
	_ = l_myClass
	var l_lineBreak int64 = p_lineBreak
	_ = l_lineBreak
	if jt(jb((l_myClass != 0))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		var l_classes int64 = jm_getClasses_0(l_myClass)
		_ = l_classes
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_lineBreak)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d51f207f583d, "Class: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(l_myClass))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_772daa8b0ce6, " uses "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, jr_alen(l_classes))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_93b8cc441739, " other classes"))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_lineBreak)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_lineBreak)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5c444e681be2, "Classes: "))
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
			var jfirst_N67262 bool = true
			_ = jfirst_N67262
			for {
				if (!jfirst_N67262) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67262 = false
				if (!jt(jb((l_index < jr_alen(l_classes))))) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d51f207f583d, "Class: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_classes, l_index)))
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
		jm_append_1__hU(l_stringBuffer, InterfaceUtil__s_viewAll_2__hOS(l_myClass, l_lineBreak))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_lineBreak)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hU(l_stringBuffer, ConstructorUtil__s_viewAll_2__hOS(l_myClass, l_lineBreak))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_lineBreak)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hU(l_stringBuffer, MethodUtil__s_viewAll_2__hOS(l_myClass, l_lineBreak))
		if (jexc != 0) {
			return 0
		}
		return jm_toString_0(l_stringBuffer)
	} else {
		return jr_literal(&jls_7896139e8b29, "Class Null")
	}
	return 0
	return 0
}
var jls_7183f426f565 int64 = 0
var jls_d51f207f583d int64 = 0
var jls_772daa8b0ce6 int64 = 0
var jls_93b8cc441739 int64 = 0
var jls_5c444e681be2 int64 = 0
var jls_7896139e8b29 int64 = 0

