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
// jclass InterfaceUtil extends Object
var InterfaceUtil__sinit int64 = 0
func InterfaceUtil__clinit() int64 {
	if (InterfaceUtil__sinit != 0) {
		return 0
	}
	InterfaceUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InterfaceUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func InterfaceUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InterfaceUtil__initFields(this)
	return 0
	return 0
}
func InterfaceUtil__new_0() int64 {
	InterfaceUtil__clinit()
	var this int64 = jnew(jcid_InterfaceUtil, jsize_InterfaceUtil)
	_ = this
	InterfaceUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InterfaceUtil__s_viewAll_2__pOS(p_myClass int64, p_lineBreak int64) int64 {
	InterfaceUtil__clinit()
	var l_myClass int64 = p_myClass
	_ = l_myClass
	var l_lineBreak int64 = p_lineBreak
	_ = l_lineBreak
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_interfaces int64 = jm_getInterfaces_0(l_myClass)
	_ = l_interfaces
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_lineBreak)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d185aea1f9bf, "Interfaces: "))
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
		var jfirst_N66867 bool = true
		_ = jfirst_N66867
		for {
			if (!jfirst_N66867) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66867 = false
			if (!jt(jb((l_index < jr_alen(l_interfaces))))) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6f262d4b6cd1, "Interface: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_interfaces, l_index)))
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
func InterfaceUtil__s_getClass_2__pSA(p_interfaceName int64, p_interfaces int64) int64 {
	InterfaceUtil__clinit()
	var l_interfaceName int64 = p_interfaceName
	_ = l_interfaceName
	var l_interfaces int64 = p_interfaces
	_ = l_interfaces
	if jt(jb((jt(jb((jt(jb((l_interfaceName != 0))) && jt(jb((l_interfaces != 0)))))) && jt(jb((jr_alen(l_interfaces) > 0)))))) {
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N67238 bool = true
			_ = jfirst_N67238
			for {
				if (!jfirst_N67238) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67238 = false
				if (!jt(jb((l_index < jr_alen(l_interfaces))))) {
					break
				}
				if jt(jb((jm_indexOf_1__hS(jm_getName_0(jr_aget(l_interfaces, l_index)), l_interfaceName) >= 0))) {
					return jr_aget(l_interfaces, l_index)
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
	return 0
}
func InterfaceUtil__s_isImplemented_2__pOO(p_clazz int64, p_anyType int64) int64 {
	InterfaceUtil__clinit()
	var l_clazz int64 = p_clazz
	_ = l_clazz
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_classes int64 = jm_getInterfaces_0(jr_classNameOf(l_anyType))
	_ = l_classes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67567 bool = true
		_ = jfirst_N67567
		for {
			if (!jfirst_N67567) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67567 = false
			if (!jt(jb((l_index < jr_alen(l_classes))))) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getName_0(l_clazz), jm_getName_0(jr_aget(l_classes, l_index))) == 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func InterfaceUtil__s_isImplemented_2__pSO(p_className int64, p_anyType int64) int64 {
	InterfaceUtil__clinit()
	var l_className int64 = p_className
	_ = l_className
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_classes int64 = jm_getInterfaces_0(jr_classNameOf(l_anyType))
	_ = l_classes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67856 bool = true
		_ = jfirst_N67856
		for {
			if (!jfirst_N67856) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67856 = false
			if (!jt(jb((l_index < jr_alen(l_classes))))) {
				break
			}
			if jt(jb((jm_indexOf_1__hS(jm_getName_0(jr_aget(l_classes, l_index)), l_className) == 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func InterfaceUtil__s_isImplementedView_2__pOO(p_clazz int64, p_anyType int64) int64 {
	InterfaceUtil__clinit()
	var l_clazz int64 = p_clazz
	_ = l_clazz
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_classes int64 = jm_getInterfaces_0(jr_classNameOf(l_anyType))
	_ = l_classes
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_743eb7d2d744, "isImplementedView: \x0a"))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68210 bool = true
		_ = jfirst_N68210
		for {
			if (!jfirst_N68210) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68210 = false
			if (!jt(jb((l_index < jr_alen(l_classes))))) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(l_clazz))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_35016e64552c, " should be = "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_classes, l_index)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_aget(l_classes, l_index)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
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
var jls_d185aea1f9bf int64 = 0
var jls_6f262d4b6cd1 int64 = 0
var jls_743eb7d2d744 int64 = 0
var jls_35016e64552c int64 = 0

