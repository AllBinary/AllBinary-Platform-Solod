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
// jpackage org.allbinary.business.user.commerce.inventory.basket
// jclass BasketReview extends Object
// jfield BasketReview items
var BasketReview__sinit int64 = 0
func BasketReview__clinit() int64 {
	if (BasketReview__sinit != 0) {
		return 0
	}
	BasketReview__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasketReview__initFields(this int64) int64 {
	BasketReview__uset_items(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketReview__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasketReview__initFields(this)
	return 0
	return 0
}
func BasketReview__new_0() int64 {
	BasketReview__clinit()
	var this int64 = jnew(jcid_BasketReview, jsize_BasketReview)
	_ = this
	BasketReview__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasketReview__m_isValid_0(this int64) int64 {
	return 1
	return 0
	return 0
}
func BasketReview__m_addItem_1__pO(this int64, p_item int64) int64 {
	var l_item int64 = p_item
	_ = l_item
	jm_add_1__hO(BasketReview__uget_items(this), l_item)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketReview__m_getItems_0(this int64) int64 {
	return BasketReview__uget_items(this)
	return 0
	return 0
}
func BasketReview__m_removeItem_1__pS(this int64, p_id int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_itemArray int64 = jm_toArray_0(BasketReview__uget_items(this))
	_ = l_itemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_itemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72493 bool = true
		_ = jfirst_N72493
		for {
			if (!jfirst_N72493) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72493 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jr_aget(l_itemArray, l_index)
			_ = l_item
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getId_0(l_item), l_id) == 0))) {
				jm_remove_1__hO(BasketReview__uget_items(this), l_item)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketReview__m_adjustItem_2__pSS(this int64, p_id int64, p_num int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_num int64 = p_num
	_ = l_num
	var l_itemArray int64 = jm_toArray_0(BasketReview__uget_items(this))
	_ = l_itemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_itemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72864 bool = true
		_ = jfirst_N72864
		for {
			if (!jfirst_N72864) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72864 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jr_aget(l_itemArray, l_index)
			_ = l_item
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getId_0(l_item), l_id) == 0))) {
				jm_setNumber_1__hS(l_item, l_num)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketReview__m_getTotalWeight_0(this int64) int64 {
	var l_weightFloat int64 = jd(0.0)
	_ = l_weightFloat
	var l_itemArray int64 = jm_toArray_0(BasketReview__uget_items(this))
	_ = l_itemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_itemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73276 bool = true
		_ = jfirst_N73276
		for {
			if (!jfirst_N73276) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73276 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jr_aget(l_itemArray, l_index)
			_ = l_item
			if (jexc != 0) {
				break
			}
			l_weightFloat = jd2f(jd((jf(l_weightFloat) + jf(jm_floatValue_0(Float__new_1(jm_getWeight_0(l_item)))))))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(Float__new_1(l_weightFloat))
	return 0
	return 0
}
func BasketReview__m_getNumberOfItems_0(this int64) int64 {
	return Integer__new_1(jm_size_0(BasketReview__uget_items(this)))
	return 0
	return 0
}
func BasketReview__m_getIds_0(this int64) int64 {
	var l_idSet int64 = HashSet__new_0()
	_ = l_idSet
	if (jexc != 0) {
		return 0
	}
	var l_itemArray int64 = jm_toArray_0(BasketReview__uget_items(this))
	_ = l_itemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_itemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73741 bool = true
		_ = jfirst_N73741
		for {
			if (!jfirst_N73741) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73741 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jr_aget(l_itemArray, l_index)
			_ = l_item
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_idSet, jm_getId_0(l_item))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_idSet
	return 0
	return 0
}
func BasketReview__m_getNumberOf_1__pS(this int64, p_id int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_itemArray int64 = jm_toArray_0(BasketReview__uget_items(this))
	_ = l_itemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_itemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74071 bool = true
		_ = jfirst_N74071
		for {
			if (!jfirst_N74071) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74071 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jr_aget(l_itemArray, l_index)
			_ = l_item
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getId_0(l_item), l_id) == 0))) {
				return Integer__new_1(jm_getNumber_0(l_item))
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return Integer__new_1(0)
	return 0
	return 0
}
func BasketReview__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, BasketData__sget_BASKET())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_itemArray int64 = jm_toArray_0(BasketReview__uget_items(this))
	_ = l_itemArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_itemArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74533 bool = true
		_ = jfirst_N74533
		for {
			if (!jfirst_N74533) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74533 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_item int64 = jr_aget(l_itemArray, l_index)
			_ = l_item
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(ItemView__new_2(l_item, BasicArrayListD__new_0()), l_document))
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

