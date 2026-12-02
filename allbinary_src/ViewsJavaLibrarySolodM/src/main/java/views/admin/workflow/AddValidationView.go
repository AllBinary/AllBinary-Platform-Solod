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
// jclass AddValidationView extends WorkFlowView implements ValidationComponentInterface
// jfield AddValidationView logUtil abeClientInformation
var AddValidationView__sinit int64 = 0
func AddValidationView__clinit() int64 {
	if (AddValidationView__sinit != 0) {
		return 0
	}
	AddValidationView__sinit = 1
	WorkFlowView__clinit()
	return 0
	return 0
}
func AddValidationView__initFields(this int64) int64 {
	AddValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AddValidationView__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AddValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	WorkFlowView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	AddValidationView__initFields(this)
	AddValidationView__uset_workFlowInterface(this, jm_getInstance_3__hOUU(NewWorkFlowFactory__s_getInstance_0(), AddValidationView__uget_abeClientInformation(this), jm_getPropertiesHashMap_0(this), jm_getPageContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AddValidationView__new_1(p_transformInfoInterface int64) int64 {
	AddValidationView__clinit()
	var this int64 = jnew(jcid_AddValidationView, jsize_AddValidationView)
	_ = this
	AddValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AddValidationView__m_isValid_0(this int64) int64 {
	for {
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AddValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(AddValidationView__uget_commonStrings(this)), l_e)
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
func AddValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_get_2__hSS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), jm_getName_0(AddValidationView__uget_workFlowInterface(this)), jm_getStoreName_0(jm_getTransformInfoInterface_0(this))) != 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddValidationView__uget_logUtil(this), jr_literal(&jls_9fa961c56997, "Workflow already exist"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_22d61877ad6b, "The WorkFlow name you selected is already in use.<br/>  Please select another Name.<br />"))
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
			jm_put_4__hSOSU(AddValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_cdc5e5a235ba, "Error Getting Validation Info")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AddValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func AddValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func AddValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return WorkFlowView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_bc0fab22a556 int64 = 0
var jls_9fa961c56997 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_22d61877ad6b int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_cdc5e5a235ba int64 = 0

