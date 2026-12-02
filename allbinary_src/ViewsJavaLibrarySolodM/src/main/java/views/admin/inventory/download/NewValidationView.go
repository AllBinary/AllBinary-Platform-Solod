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
// jpackage views.admin.inventory.download
// jclass NewValidationView extends DownloadableInventoryItemView implements ValidationComponentInterface
var NewValidationView__sinit int64 = 0
func NewValidationView__clinit() int64 {
	if (NewValidationView__sinit != 0) {
		return 0
	}
	NewValidationView__sinit = 1
	DownloadableInventoryItemView__clinit()
	return 0
	return 0
}
func NewValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func NewValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	DownloadableInventoryItemView__init_2(this, l_transformInfoInterface, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	NewValidationView__initFields(this)
	NewValidationView__uset_itemInterface(this, BasicItem__new_0())
	if (jexc != 0) {
		return 0
	}
	NewValidationView__uset_downloadableItem(this, DownloadableItem__new_1(jm_getId_0(NewValidationView__uget_itemInterface(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewValidationView__new_1(p_transformInfoInterface int64) int64 {
	NewValidationView__clinit()
	var this int64 = jnew(jcid_NewValidationView, jsize_NewValidationView)
	_ = this
	NewValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NewValidationView__m_isValid_0(this int64) int64 {
	for {
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	return 0
	return 0
}
func NewValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NewValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func NewValidationView__m_validationInfo_0(this int64) int64 {
	return jr_literal(&jls_21119167b751, "Error Creating New Downloadable Item")
	return 0
	return 0
}
func NewValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return DownloadableInventoryItemView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_21119167b751 int64 = 0

