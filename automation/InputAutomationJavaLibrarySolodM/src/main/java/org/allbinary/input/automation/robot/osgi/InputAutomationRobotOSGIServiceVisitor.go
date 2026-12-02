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
// jpackage org.allbinary.input.automation.robot.osgi
// jclass InputAutomationRobotOSGIServiceVisitor extends Object implements OSGIServiceVisitorInterface
// jfield InputAutomationRobotOSGIServiceVisitor logUtil commonStrings
var InputAutomationRobotOSGIServiceVisitor__sinit int64 = 0
func InputAutomationRobotOSGIServiceVisitor__clinit() int64 {
	if (InputAutomationRobotOSGIServiceVisitor__sinit != 0) {
		return 0
	}
	InputAutomationRobotOSGIServiceVisitor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationRobotOSGIServiceVisitor__initFields(this int64) int64 {
	InputAutomationRobotOSGIServiceVisitor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationRobotOSGIServiceVisitor__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotOSGIServiceVisitor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationRobotOSGIServiceVisitor__initFields(this)
	return 0
	return 0
}
func InputAutomationRobotOSGIServiceVisitor__new_0() int64 {
	InputAutomationRobotOSGIServiceVisitor__clinit()
	var this int64 = jnew(jcid_InputAutomationRobotOSGIServiceVisitor, jsize_InputAutomationRobotOSGIServiceVisitor)
	_ = this
	InputAutomationRobotOSGIServiceVisitor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationRobotOSGIServiceVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	return jm_visit_1__hO(this, l_anyType)
	return 0
	return 0
}
func InputAutomationRobotOSGIServiceVisitor__m_visit_1__pO(this int64, p_osgiServiceInterface int64) int64 {
	var l_osgiServiceInterface int64 = p_osgiServiceInterface
	_ = l_osgiServiceInterface
	for {
		jm_putF_3__hSOS(InputAutomationRobotOSGIServiceVisitor__uget_logUtil(this), jgetf_START(InputAutomationRobotOSGIServiceVisitor__uget_commonStrings(this)), this, jr_literal(&jls_a03dc981f84f, "visit"))
		if (jexc != 0) {
			break
		}
		var l_inputAutomationRobotServiceInterface int64 = l_osgiServiceInterface
		_ = l_inputAutomationRobotServiceInterface
		var l_inputRobotInterfaceArray int64 = jm_getInputRobotInterfaceArray_0(l_inputAutomationRobotServiceInterface)
		_ = l_inputRobotInterfaceArray
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N68955 bool = true
			_ = jfirst_N68955
			for {
				if (!jfirst_N68955) {
					l_index = ji((l_index + 1))
				}
				jfirst_N68955 = false
				if (!jt(jb((l_index < jr_alen(l_inputRobotInterfaceArray))))) {
					break
				}
				jm_putF_3__hSOS(InputAutomationRobotOSGIServiceVisitor__uget_logUtil(this), jr_concat(jr_literal(&jls_d5b2fbc139ce, "Adding: "), jm_getName_0(jr_aget(l_inputRobotInterfaceArray, l_index))), this, jr_literal(&jls_a03dc981f84f, "visit"))
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(InputRobotFactory__s_getInstance_0(), jr_aget(l_inputRobotInterfaceArray, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(InputAutomationRobotOSGIServiceVisitor__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationRobotOSGIServiceVisitor__uget_commonStrings(this)), this, jr_literal(&jls_a03dc981f84f, "visit"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_a03dc981f84f int64 = 0
var jls_d5b2fbc139ce int64 = 0

