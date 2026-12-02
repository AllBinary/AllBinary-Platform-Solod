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
// jpackage views.admin.workflow
// jclass WorkFlowsView extends HttpStoreComponentView implements DomNodeInterface
// jfield WorkFlowsView logUtil workFlowsVector
var WorkFlowsView__sinit int64 = 0
func WorkFlowsView__clinit() int64 {
	if (WorkFlowsView__sinit != 0) {
		return 0
	}
	WorkFlowsView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func WorkFlowsView__initFields(this int64) int64 {
	WorkFlowsView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowsView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	WorkFlowsView__initFields(this)
	WorkFlowsView__uset_workFlowsVector(this, jm_get_1__hS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), jm_getStoreName_0(jm_getWeblisketSession_0(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowsView__new_1(p_transformInfoInterface int64) int64 {
	WorkFlowsView__clinit()
	var this int64 = jnew(jcid_WorkFlowsView, jsize_WorkFlowsView)
	_ = this
	WorkFlowsView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowsView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowsView__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		return HttpStoreComponentView__m_view_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowsView__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowsView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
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
func WorkFlowsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_node int64 = jm_createElement_1__hS(l_document, jgetf_WORKFLOWS(WorkFlowData__s_getInstance_0()))
		_ = l_node
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(WorkFlowsView__uget_workFlowsVector(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71751 bool = true
			_ = jfirst_N71751
			for {
				if (!jfirst_N71751) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71751 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_workFlowInterface int64 = jm_get_1__hI(WorkFlowsView__uget_workFlowsVector(this), l_index)
				_ = l_workFlowInterface
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowsView__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowsView__uget_commonStrings(this)), this, jr_literal(&jls_e6b273956054, "toXmlNode()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_31561f353a43 int64 = 0
var jls_e6b273956054 int64 = 0

