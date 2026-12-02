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
// jpackage views.admin.inventory
// jclass EditValidationView extends InventoryItemView implements ValidationComponentInterface
// jfield EditValidationView id
var EditValidationView__sinit int64 = 0
func EditValidationView__clinit() int64 {
	if (EditValidationView__sinit != 0) {
		return 0
	}
	EditValidationView__sinit = 1
	InventoryItemView__clinit()
	return 0
	return 0
}
func EditValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func EditValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	InventoryItemView__init_2(this, l_transformInfoInterface, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	EditValidationView__initFields(this)
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationView__new_1(p_transformInfoInterface int64) int64 {
	EditValidationView__clinit()
	var this int64 = jnew(jcid_EditValidationView, jsize_EditValidationView)
	_ = this
	EditValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EditValidationView__m_getFormData_0(this int64) int64 {
	var l_hashMap int64 = jm_toHashMap_0(RequestParams__new_1(EditValidationView__uget_request(this)))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_hashMap == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_ec8891bd40c4, "No Request Params Found")))
		if (jexc != 0) {
			return 0
		}
	}
	EditValidationView__uset_id(this, jm_get_1__hS(l_hashMap, jgetf_ID(EditValidationView__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationView__m_isValid_0(this int64) int64 {
	if jt(jb((jt(jb((EditValidationView__uget_id(this) == 0))) || jt(jnot(jm_isNumber_1__hS(StringValidationUtil__s_getInstance_0(), EditValidationView__uget_id(this))))))) {
		return 0
	}
	EditValidationView__uset_itemInterface(this, jm_getItem_1__hS(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), EditValidationView__uget_id(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((EditValidationView__uget_itemInterface(this) == 0))) {
		return 0
	}
	var l_downloadable int64 = Integer__s_parseInt_1__hS(jm_getDownloads_0(EditValidationView__uget_itemInterface(this)))
	_ = l_downloadable
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_downloadable != 0))) {
		var l_downloadItemsEntity int64 = jm_getDownloadItemsEntityInstance_0(DownloadItemsEntityFactory__s_getInstance_0())
		_ = l_downloadItemsEntity
		if (jexc != 0) {
			return 0
		}
		EditValidationView__uset_downloadableItemVector(this, jm_getForItem_1__hS(l_downloadItemsEntity, jm_getId_0(EditValidationView__uget_itemInterface(this))))
		if (jexc != 0) {
			return 0
		}
	}
	return 1
	return 0
	return 0
}
func EditValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func EditValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func EditValidationView__m_validationInfo_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((EditValidationView__uget_id(this) == 0))) || jt(jnot(jm_isNumber_1__hS(StringValidationUtil__s_getInstance_0(), EditValidationView__uget_id(this))))))) {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4c6413c8ed17, "Id is not valid.<br />"))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_getItem_1__hS(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), EditValidationView__uget_id(this)) == 0))) {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_963034000375, "Item does not exist.<br />"))
		if (jexc != 0) {
			return 0
		}
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func EditValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return InventoryItemView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_ec8891bd40c4 int64 = 0
var jls_4c6413c8ed17 int64 = 0
var jls_963034000375 int64 = 0

