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
// jclass BasicItemView extends Object implements DomNodeInterface
// jfield BasicItemView logUtil commonStrings basicItemData itemInterface vector
var BasicItemView__sinit int64 = 0
func BasicItemView__clinit() int64 {
	if (BasicItemView__sinit != 0) {
		return 0
	}
	BasicItemView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicItemView__initFields(this int64) int64 {
	BasicItemView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicItemView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicItemView__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicItemView__init_2(this int64, p_itemInterface int64, p_vector int64) int64 {
	var l_itemInterface int64 = p_itemInterface
	_ = l_itemInterface
	var l_vector int64 = p_vector
	_ = l_vector
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicItemView__initFields(this)
	BasicItemView__uset_itemInterface(this, l_itemInterface)
	BasicItemView__uset_vector(this, l_vector)
	return 0
	return 0
}
func BasicItemView__new_2(p_itemInterface int64, p_vector int64) int64 {
	BasicItemView__clinit()
	var this int64 = jnew(jcid_BasicItemView, jsize_BasicItemView)
	_ = this
	BasicItemView__init_2(this, p_itemInterface, p_vector)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicItemView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRODUCTSEARCHLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(BasicItemView__uget_logUtil(this), jgetf_START(BasicItemView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_hashMap int64 = jm_toHashMap_0(BasicItemView__uget_itemInterface(this))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_EMPTY_STRING int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	_ = l_EMPTY_STRING
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_IMAGE(BasicItemView__uget_basicItemData(this)), l_EMPTY_STRING)
	if (jexc != 0) {
		return 0
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_keySet int64 = jm_keySet_0(l_hashMap)
	_ = l_keySet
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_createElement_1__hS(l_document, jgetf_ITEM(BasicItemView__uget_basicItemData(this)))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_nameArray int64 = jm_toArray_0(l_keySet)
	_ = l_nameArray
	if (jexc != 0) {
		return 0
	}
	var l_size2 int64 = jr_alen(l_nameArray)
	_ = l_size2
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70931 bool = true
		_ = jfirst_N70931
		for {
			if (!jfirst_N70931) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70931 = false
			if (!jt(jb((l_index < l_size2)))) {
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
	var l_totalNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_TOTAL(BasicItemView__uget_basicItemData(this)), jm_toString_0(jm_getTotal_0(BasicItemView__uget_itemInterface(this))))
	_ = l_totalNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_totalNode)
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(BasicItemView__uget_vector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71420 bool = true
		_ = jfirst_N71420
		for {
			if (!jfirst_N71420) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71420 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_domNodeInterface int64 = jm_get_1__hI(BasicItemView__uget_vector(this), l_index)
			_ = l_domNodeInterface
			if (jexc != 0) {
				break
			}
			var l_customNode int64 = jm_toXmlNode_1__hO(l_domNodeInterface, l_document)
			_ = l_customNode
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hO(l_node, l_customNode)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func BasicItemView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func BasicItemView__m_view_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_8cdc0846775d int64 = 0

