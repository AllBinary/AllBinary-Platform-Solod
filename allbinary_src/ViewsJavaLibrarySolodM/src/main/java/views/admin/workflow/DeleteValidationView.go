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
// jclass DeleteValidationView extends WorkFlowView implements ValidationComponentInterface
// jfield DeleteValidationView logUtil workFlowName
var DeleteValidationView__sinit int64 = 0
func DeleteValidationView__clinit() int64 {
	if (DeleteValidationView__sinit != 0) {
		return 0
	}
	DeleteValidationView__sinit = 1
	WorkFlowView__clinit()
	return 0
	return 0
}
func DeleteValidationView__initFields(this int64) int64 {
	DeleteValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	WorkFlowView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	DeleteValidationView__initFields(this)
	DeleteValidationView__uset_workFlowName(this, jm_getParameter_1__hS(jm_getRequest_0(jm_getPageContext_0(this)), jgetf_NAME(WorkFlowData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(DeleteValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_06c189f44fdc, "Name: "), DeleteValidationView__uget_workFlowName(this)), this, jgetf_CONSTRUCTOR(DeleteValidationView__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func DeleteValidationView__new_1(p_transformInfoInterface int64) int64 {
	DeleteValidationView__clinit()
	var this int64 = jnew(jcid_DeleteValidationView, jsize_DeleteValidationView)
	_ = this
	DeleteValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DeleteValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((DeleteValidationView__uget_workFlowName(this) == 0))) {
			return 0
		}
		if jt(jb((jm_get_2__hSS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), DeleteValidationView__uget_workFlowName(this), jm_getStoreName_0(jm_getWeblisketSession_0(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DeleteValidationView__uget_logUtil(this), jr_literal(&jls_2109f5c7b259, "WorkFlow does not exist."), this, jgetf_IS_VALID(DeleteValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DeleteValidationView__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(DeleteValidationView__uget_commonStrings(this)), l_e)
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
func DeleteValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((DeleteValidationView__uget_workFlowName(this) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_002378014212, "WorkFlow name is invalid<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_get_2__hSS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), DeleteValidationView__uget_workFlowName(this), jm_getStoreName_0(jm_getWeblisketSession_0(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DeleteValidationView__uget_logUtil(this), jr_literal(&jls_2109f5c7b259, "WorkFlow does not exist."), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b0cc1320d8a2, "WorkFlow does not exist<br />"))
			if (jexc != 0) {
				break
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DeleteValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DeleteValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func DeleteValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return WorkFlowView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_06c189f44fdc int64 = 0
var jls_2109f5c7b259 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_002378014212 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_b0cc1320d8a2 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_fe2bbede6208 int64 = 0

