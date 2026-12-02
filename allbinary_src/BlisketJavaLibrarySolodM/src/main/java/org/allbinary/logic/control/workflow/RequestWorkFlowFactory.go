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
// jclass RequestWorkFlowFactory extends Object
var RequestWorkFlowFactory__sinit int64 = 0
func RequestWorkFlowFactory__clinit() int64 {
	if (RequestWorkFlowFactory__sinit != 0) {
		return 0
	}
	RequestWorkFlowFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RequestWorkFlowFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func RequestWorkFlowFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RequestWorkFlowFactory__initFields(this)
	return 0
	return 0
}
func RequestWorkFlowFactory__new_0() int64 {
	RequestWorkFlowFactory__clinit()
	var this int64 = jnew(jcid_RequestWorkFlowFactory, jsize_RequestWorkFlowFactory)
	_ = this
	RequestWorkFlowFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RequestWorkFlowFactory__s_getInstance_4__pOOOO(p_request int64, p_response int64, p_servletConfig int64, p_servletContext int64) int64 {
	RequestWorkFlowFactory__clinit()
	var l_request int64 = p_request
	_ = l_request
	var l_response int64 = p_response
	_ = l_response
	var l_servletConfig int64 = p_servletConfig
	_ = l_servletConfig
	var l_servletContext int64 = p_servletContext
	_ = l_servletContext
	var l_httpRequest int64 = l_request
	_ = l_httpRequest
	var l_requestCommand int64 = jm_getPathInfo_0(l_httpRequest)
	_ = l_requestCommand
	if (jexc != 0) {
		return 0
	}
	var l_index int64 = jm_indexOf_1__hS(l_requestCommand, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	_ = l_index
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_substring_2__hII(l_requestCommand, 0, l_index)
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	var l_requestName int64 = jm_substring_2__hII(l_requestCommand, l_index, jm_length_0(l_requestCommand))
	_ = l_requestName
	if (jexc != 0) {
		return 0
	}
	return jm_get_2__hSS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), l_requestName, l_storeName)
	return 0
	return 0
}
func RequestWorkFlowFactory__s_getInstance_2__pOO(p_hashMap int64, p_pageContext int64) int64 {
	RequestWorkFlowFactory__clinit()
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_workFlowName int64 = jm_getParameter_1__hS(jm_getRequest_0(l_pageContext), jgetf_NAME(WorkFlowData__s_getInstance_0()))
	_ = l_workFlowName
	if (jexc != 0) {
		return 0
	}
	var l_weblisketSession int64 = WeblisketSession__new_2(l_hashMap, l_pageContext)
	_ = l_weblisketSession
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_getStoreName_0(l_weblisketSession)
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	return jm_get_2__hSS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), l_workFlowName, l_storeName)
	return 0
	return 0
}

