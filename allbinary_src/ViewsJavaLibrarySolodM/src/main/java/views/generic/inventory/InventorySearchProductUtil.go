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
// jpackage views.generic.inventory
// jclass InventorySearchProductUtil extends Object
// jfield InventorySearchProductUtil logUtil commonStrings ITEM_NOT_FOUND
var InventorySearchProductUtil__sinit int64 = 0
var InventorySearchProductUtil__sv_instance int64 = 0
func InventorySearchProductUtil__sget_instance() int64 {
	InventorySearchProductUtil__clinit()
	return InventorySearchProductUtil__sv_instance
	return 0
}
func InventorySearchProductUtil__sset_instance(v int64) int64 {
	InventorySearchProductUtil__clinit()
	InventorySearchProductUtil__sv_instance = v
	return v
	return 0
}
func InventorySearchProductUtil__clinit() int64 {
	if (InventorySearchProductUtil__sinit != 0) {
		return 0
	}
	InventorySearchProductUtil__sinit = 1
	Object__clinit()
	InventorySearchProductUtil__sv_instance = InventorySearchProductUtil__new_0()
	return 0
	return 0
}
func InventorySearchProductUtil__initFields(this int64) int64 {
	InventorySearchProductUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InventorySearchProductUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InventorySearchProductUtil__uset_ITEM_NOT_FOUND(this, jr_literal(&jls_185fbcc65571, "Item Not Found."))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventorySearchProductUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InventorySearchProductUtil__initFields(this)
	return 0
}
func InventorySearchProductUtil__new_0() int64 {
	InventorySearchProductUtil__clinit()
	var this int64 = jnew(jcid_InventorySearchProductUtil, jsize_InventorySearchProductUtil)
	_ = this
	InventorySearchProductUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventorySearchProductUtil__s_getInstance_0() int64 {
	InventorySearchProductUtil__clinit()
	return InventorySearchProductUtil__sget_instance()
	return 0
	return 0
}
func InventorySearchProductUtil__m_getProduct_3__pOOS(this int64, p_abeClientInformation int64, p_searchRequest int64, p_product int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_searchRequest int64 = p_searchRequest
	_ = l_searchRequest
	var l_product int64 = p_product
	_ = l_product
	for {
		var l_inventoryEntityInterface int64 = jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0())
		_ = l_inventoryEntityInterface
		if (jexc != 0) {
			break
		}
		var l_itemInterface int64 = jm_getItem_1__hS(l_inventoryEntityInterface, l_product)
		_ = l_itemInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((l_itemInterface != 0))) {
			var l_viewDocumentInterface int64 = TransformStoreDocumentFactory__s_getInstance_1__hO(l_searchRequest)
			_ = l_viewDocumentInterface
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(jm_getBaseNode_0(l_viewDocumentInterface), jm_toXmlNode_1__hU(BasicItemView__new_2(l_itemInterface, BasicArrayListD__new_0()), jm_getDoc_0(l_viewDocumentInterface)))
			if (jexc != 0) {
				break
			}
			var l_success int64 = XmlDocumentHelper__s_toString_1__hU(jm_getDoc_0(l_viewDocumentInterface))
			_ = l_success
			if (jexc != 0) {
				break
			}
			var l_outputStr int64 = jm_translate_1__hS(StoreTransformer__new_2(l_abeClientInformation, TransformInfoHttpSearch__new_1(l_searchRequest)), l_success)
			_ = l_outputStr
			if (jexc != 0) {
				break
			}
			return l_outputStr
		} else {
			return InventorySearchProductUtil__uget_ITEM_NOT_FOUND(this)
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRODUCTSEARCHLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventorySearchProductUtil__uget_logUtil(this), jgetf_FAILURE(InventorySearchProductUtil__uget_commonStrings(this)), this, jr_literal(&jls_224dd6da4d21, "getProduct"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(Exception__new_1(jr_literal(&jls_e37e8b683be5, "Failed to getProduct")))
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
var jls_185fbcc65571 int64 = 0
var jls_224dd6da4d21 int64 = 0
var jls_e37e8b683be5 int64 = 0

