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
// jclass DeleteFileValidationView extends DownloadableInventoryItemView implements ValidationComponentInterface
// jfield DeleteFileValidationView downloadItemId
var DeleteFileValidationView__sinit int64 = 0
func DeleteFileValidationView__clinit() int64 {
	if (DeleteFileValidationView__sinit != 0) {
		return 0
	}
	DeleteFileValidationView__sinit = 1
	DownloadableInventoryItemView__clinit()
	return 0
	return 0
}
func DeleteFileValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func DeleteFileValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	DownloadableInventoryItemView__init_2(this, l_transformInfoInterface, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	DeleteFileValidationView__initFields(this)
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteFileValidationView__new_1(p_transformInfoInterface int64) int64 {
	DeleteFileValidationView__clinit()
	var this int64 = jnew(jcid_DeleteFileValidationView, jsize_DeleteFileValidationView)
	_ = this
	DeleteFileValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DeleteFileValidationView__m_getFormData_0(this int64) int64 {
	var l_hashMap int64 = jm_toHashMap_0(RequestParams__new_1(DeleteFileValidationView__uget_request(this)))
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
	DeleteFileValidationView__uset_id(this, jm_get_1__hS(l_hashMap, jgetf_ID(DeleteFileValidationView__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	DeleteFileValidationView__uset_downloadItemId(this, jm_get_1__hS(l_hashMap, DownloadItemData__sget_ID()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteFileValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jt(jb((DeleteFileValidationView__uget_id(this) == 0))) || jt(jnot(jm_isNumber_1__hU(StringValidationUtil__s_getInstance_0(), DeleteFileValidationView__uget_id(this))))))) {
			return 0
		}
		var l_inventoryEntity int64 = jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0())
		_ = l_inventoryEntity
		if (jexc != 0) {
			break
		}
		DeleteFileValidationView__uset_itemInterface(this, jm_getItem_1__hU(l_inventoryEntity, DeleteFileValidationView__uget_id(this)))
		if (jexc != 0) {
			break
		}
		if jt(jb((DeleteFileValidationView__uget_itemInterface(this) == 0))) {
			return 0
		}
		var l_downloadItemsEntity int64 = jm_getDownloadItemsEntityInstance_0(DownloadItemsEntityFactory__s_getInstance_0())
		_ = l_downloadItemsEntity
		if (jexc != 0) {
			break
		}
		var l_vector int64 = jm_getForItem_2__hUS(l_downloadItemsEntity, DeleteFileValidationView__uget_id(this), DeleteFileValidationView__uget_downloadItemId(this))
		_ = l_vector
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_size_0(l_vector) != 1))) {
			return 0
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteFileValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DeleteFileValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func DeleteFileValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((DeleteFileValidationView__uget_id(this) == 0))) || jt(jnot(jm_isNumber_1__hU(StringValidationUtil__s_getInstance_0(), DeleteFileValidationView__uget_id(this))))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4c6413c8ed17, "Id is not valid.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_getItem_1__hU(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), DeleteFileValidationView__uget_id(this)) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_963034000375, "Item does not exist.<br />"))
			if (jexc != 0) {
				break
			}
		}
		var l_downloadItemsEntity int64 = jm_getDownloadItemsEntityInstance_0(DownloadItemsEntityFactory__s_getInstance_0())
		_ = l_downloadItemsEntity
		if (jexc != 0) {
			break
		}
		var l_vector int64 = jm_getForItem_2__hUS(l_downloadItemsEntity, DeleteFileValidationView__uget_id(this), DeleteFileValidationView__uget_downloadItemId(this))
		_ = l_vector
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_size_0(l_vector) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_455b22710c9c, "DownloadItem does not exist.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_size_0(l_vector) > 1))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9f88f493721a, "To Many DownloadItems exist.<br />"))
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
		return jr_literal(&jls_dce4eb2c2b8a, "Unkown Validation Error.<br />")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteFileValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return DownloadableInventoryItemView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_ec8891bd40c4 int64 = 0
var jls_4c6413c8ed17 int64 = 0
var jls_963034000375 int64 = 0
var jls_455b22710c9c int64 = 0
var jls_9f88f493721a int64 = 0
var jls_dce4eb2c2b8a int64 = 0

