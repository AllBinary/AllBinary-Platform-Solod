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
// jclass WorkFlowWrapper extends Object implements WorkFlowInterface
// jfield WorkFlowWrapper logUtil commonStrings anyType
var WorkFlowWrapper__sinit int64 = 0
func WorkFlowWrapper__clinit() int64 {
	if (WorkFlowWrapper__sinit != 0) {
		return 0
	}
	WorkFlowWrapper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func WorkFlowWrapper__initFields(this int64) int64 {
	WorkFlowWrapper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WorkFlowWrapper__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowWrapper__init_1(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkFlowWrapper__initFields(this)
	WorkFlowWrapper__uset_anyType(this, l_anyType)
	return 0
	return 0
}
func WorkFlowWrapper__new_1(p_anyType int64) int64 {
	WorkFlowWrapper__clinit()
	var this int64 = jnew(jcid_WorkFlowWrapper, jsize_WorkFlowWrapper)
	_ = this
	WorkFlowWrapper__init_1(this, p_anyType)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowWrapper__m_getWorkFlowObject_0(this int64) int64 {
	return WorkFlowWrapper__uget_anyType(this)
	return 0
	return 0
}
func WorkFlowWrapper__m_getName_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(WorkFlowWrapper__uget_anyType(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_6c74d7d226ea, "getName"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, WorkFlowWrapper__uget_anyType(this), 0)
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
			jm_put_4__hSOSU(WorkFlowWrapper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowWrapper__uget_commonStrings(this)), this, jr_literal(&jls_515b6eb0b19a, "getName()"), l_e)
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
func WorkFlowWrapper__m_getStoreName_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(WorkFlowWrapper__uget_anyType(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_8bfa175a50b9, "getStoreName"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, WorkFlowWrapper__uget_anyType(this), 0)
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
			jm_put_4__hSOSU(WorkFlowWrapper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowWrapper__uget_commonStrings(this)), this, jr_literal(&jls_71fc10d474a7, "getStoreName()"), l_e)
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
func WorkFlowWrapper__m_process_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(WorkFlowWrapper__uget_anyType(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jgetf_PROCESS(WorkFlowWrapper__uget_commonStrings(this)), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, WorkFlowWrapper__uget_anyType(this), 0)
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
			jm_put_4__hSOSU(WorkFlowWrapper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowWrapper__uget_commonStrings(this)), this, jgetf_PROCESS(WorkFlowWrapper__uget_commonStrings(this)), l_e)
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
var jls_6c74d7d226ea int64 = 0
var jls_e28d51bb352b int64 = 0
var jls_515b6eb0b19a int64 = 0
var jls_8bfa175a50b9 int64 = 0
var jls_71fc10d474a7 int64 = 0

