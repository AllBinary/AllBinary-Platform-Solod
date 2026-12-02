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
// jpackage views.admin.payment.gateways
// jclass SelectExistingValidationView extends HttpStoreComponentView implements ValidationComponentInterface
var SelectExistingValidationView__sinit int64 = 0
func SelectExistingValidationView__clinit() int64 {
	if (SelectExistingValidationView__sinit != 0) {
		return 0
	}
	SelectExistingValidationView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func SelectExistingValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func SelectExistingValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	SelectExistingValidationView__initFields(this)
	return 0
	return 0
}
func SelectExistingValidationView__new_1(p_transformInfoInterface int64) int64 {
	SelectExistingValidationView__clinit()
	var this int64 = jnew(jcid_SelectExistingValidationView, jsize_SelectExistingValidationView)
	_ = this
	SelectExistingValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SelectExistingValidationView__m_isValid_0(this int64) int64 {
	return 1
	return 0
	return 0
}
func SelectExistingValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func SelectExistingValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func SelectExistingValidationView__m_validationInfo_0(this int64) int64 {
	jthrow(Exception__new_1(jr_literal(&jls_45d8fba34c97, "validationInfo")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SelectExistingValidationView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func SelectExistingValidationView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func SelectExistingValidationView__m_view_0(this int64) int64 {
	return jm_view_0(SelectExistingView__new_1(jm_getTransformInfoInterface_0(this)))
	return 0
	return 0
}
func SelectExistingValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return HttpStoreComponentView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_45d8fba34c97 int64 = 0

