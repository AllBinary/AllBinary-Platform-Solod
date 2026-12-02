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
// jpackage org.allbinary.logic.control.workflow
// jclass StoreWorkFlowWrapper extends WorkFlowWrapper
// jfield StoreWorkFlowWrapper logUtil
var StoreWorkFlowWrapper__sinit int64 = 0
func StoreWorkFlowWrapper__clinit() int64 {
	if (StoreWorkFlowWrapper__sinit != 0) {
		return 0
	}
	StoreWorkFlowWrapper__sinit = 1
	WorkFlowWrapper__clinit()
	return 0
	return 0
}
func StoreWorkFlowWrapper__initFields(this int64) int64 {
	StoreWorkFlowWrapper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreWorkFlowWrapper__init_1(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	WorkFlowWrapper__init_1(this, l_anyType)
	if (jexc != 0) {
		return 0
	}
	StoreWorkFlowWrapper__initFields(this)
	return 0
	return 0
}
func StoreWorkFlowWrapper__new_1(p_anyType int64) int64 {
	StoreWorkFlowWrapper__clinit()
	var this int64 = jnew(jcid_StoreWorkFlowWrapper, jsize_StoreWorkFlowWrapper)
	_ = this
	StoreWorkFlowWrapper__init_1(this, p_anyType)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreWorkFlowWrapper__m_getStoreName_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(jm_getWorkFlowObject_0(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_8bfa175a50b9, "getStoreName"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hUN(l_method, jm_getWorkFlowObject_0(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_e28d51bb352b, "Reflection Exception")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(StoreWorkFlowWrapper__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_71fc10d474a7, "getStoreName()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(Exception__new_1(l_error))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_8bfa175a50b9 int64 = 0
var jls_e28d51bb352b int64 = 0
var jls_71fc10d474a7 int64 = 0

