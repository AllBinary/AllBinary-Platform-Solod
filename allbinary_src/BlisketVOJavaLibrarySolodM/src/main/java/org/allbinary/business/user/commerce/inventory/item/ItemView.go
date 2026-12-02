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
// jpackage org.allbinary.business.user.commerce.inventory.item
// jclass ItemView extends Object
// jfield ItemView itemInterface vector
var ItemView__sinit int64 = 0
func ItemView__clinit() int64 {
	if (ItemView__sinit != 0) {
		return 0
	}
	ItemView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ItemView__initFields(this int64) int64 {
	return 0
	return 0
}
func ItemView__init_2(this int64, p_itemInterface int64, p_vector int64) int64 {
	var l_itemInterface int64 = p_itemInterface
	_ = l_itemInterface
	var l_vector int64 = p_vector
	_ = l_vector
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ItemView__initFields(this)
	ItemView__uset_itemInterface(this, l_itemInterface)
	ItemView__uset_vector(this, l_vector)
	return 0
	return 0
}
func ItemView__new_2(p_itemInterface int64, p_vector int64) int64 {
	ItemView__clinit()
	var this int64 = jnew(jcid_ItemView, jsize_ItemView)
	_ = this
	ItemView__init_2(this, p_itemInterface, p_vector)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ItemView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_toHashMap_0(ItemView__uget_itemInterface(this))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_keySet int64 = jm_keySet_0(l_hashMap)
	_ = l_keySet
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_createElement_1__hS(l_document, ItemData__sget_ITEM())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_basicItemView int64 = BasicItemView__new_2(ItemView__uget_itemInterface(this), ItemView__uget_vector(this))
	_ = l_basicItemView
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_basicItemView, l_document))
	if (jexc != 0) {
		return 0
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_nameArray int64 = jm_toArray_0(l_keySet)
	_ = l_nameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_nameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69586 bool = true
		_ = jfirst_N69586
		for {
			if (!jfirst_N69586) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69586 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_name int64 = jr_aget(l_nameArray, l_index)
			_ = l_name
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(l_hashMap, l_name)
			_ = l_value
			if (jexc != 0) {
				break
			}
			l_value = jm_getNonNull_1__hS(l_stringUtil, l_value)
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_name, l_value))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_shippingAddressNode int64 = jm_createElement_1__hS(l_document, StreetAddressData__sget_NAME())
	_ = l_shippingAddressNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_shippingAddressNode, jm_toXmlNode_1__hO(jm_getShippingAddress_0(ItemView__uget_itemInterface(this)), l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

