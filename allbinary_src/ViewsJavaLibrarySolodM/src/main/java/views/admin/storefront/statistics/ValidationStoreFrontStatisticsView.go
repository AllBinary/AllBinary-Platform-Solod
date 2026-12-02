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
// jpackage views.admin.storefront.statistics
// jclass ValidationStoreFrontStatisticsView extends StoreFrontStatisticsComponent implements ValidationComponentInterface
// jfield ValidationStoreFrontStatisticsView logUtil newStoreFrontInterface
var ValidationStoreFrontStatisticsView__sinit int64 = 0
func ValidationStoreFrontStatisticsView__clinit() int64 {
	if (ValidationStoreFrontStatisticsView__sinit != 0) {
		return 0
	}
	ValidationStoreFrontStatisticsView__sinit = 1
	StoreFrontStatisticsComponent__clinit()
	return 0
	return 0
}
func ValidationStoreFrontStatisticsView__initFields(this int64) int64 {
	ValidationStoreFrontStatisticsView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationStoreFrontStatisticsView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	StoreFrontStatisticsComponent__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	ValidationStoreFrontStatisticsView__initFields(this)
	return 0
	return 0
}
func ValidationStoreFrontStatisticsView__new_1(p_transformInfoInterface int64) int64 {
	ValidationStoreFrontStatisticsView__clinit()
	var this int64 = jnew(jcid_ValidationStoreFrontStatisticsView, jsize_ValidationStoreFrontStatisticsView)
	_ = this
	ValidationStoreFrontStatisticsView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidationStoreFrontStatisticsView__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationStoreFrontStatisticsView__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(ValidationStoreFrontStatisticsView__uget_commonStrings(this)), l_e)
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
func ValidationStoreFrontStatisticsView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_499f924d342b, "Never"))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationStoreFrontStatisticsView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func ValidationStoreFrontStatisticsView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func ValidationStoreFrontStatisticsView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func ValidationStoreFrontStatisticsView__m_getTransformInfoInterface_0(this int64) int64 {
	return StoreFrontStatisticsComponent__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_499f924d342b int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

