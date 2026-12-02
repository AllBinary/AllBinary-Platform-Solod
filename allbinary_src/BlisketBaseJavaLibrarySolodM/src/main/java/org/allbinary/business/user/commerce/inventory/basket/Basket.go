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
// jclass Basket extends Object implements BasketInterface Serializable
// jfield Basket items
var Basket__sinit int64 = 0
func Basket__clinit() int64 {
	if (Basket__sinit != 0) {
		return 0
	}
	Basket__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Basket__initFields(this int64) int64 {
	Basket__uset_items(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Basket__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Basket__initFields(this)
	return 0
	return 0
}
func Basket__new_0() int64 {
	Basket__clinit()
	var this int64 = jnew(jcid_Basket, jsize_Basket)
	_ = this
	Basket__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Basket__m_addItem_2__pSS(this int64, p_id int64, p_num int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_num int64 = p_num
	_ = l_num
	if jt(jm_containsKey_1__hS(Basket__uget_items(this), l_id)) {
		var l_oldNumStr int64 = jr_newString1(jm_get_1__hS(Basket__uget_items(this), l_id))
		_ = l_oldNumStr
		if (jexc != 0) {
			return 0
		}
		var l_oldNumInt int64 = Integer__s_valueOfString_1(l_oldNumStr)
		_ = l_oldNumInt
		if (jexc != 0) {
			return 0
		}
		var l_numInt int64 = Integer__s_valueOfString_1(l_num)
		_ = l_numInt
		if (jexc != 0) {
			return 0
		}
		var l_newNumInt int64 = Integer__new_1(ji((jm_intValue_0(l_oldNumInt) + jm_intValue_0(l_numInt))))
		_ = l_newNumInt
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hSS(Basket__uget_items(this), l_id, jm_toString_0(l_newNumInt))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_put_2__hSS(Basket__uget_items(this), l_id, l_num)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func Basket__m_removeItem_1__pS(this int64, p_id int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	jm_remove_1__hS(Basket__uget_items(this), l_id)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Basket__m_adjustItem_2__pSS(this int64, p_id int64, p_num int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_num int64 = p_num
	_ = l_num
	if jt(jb((jm_intValue_0(Integer__s_valueOfString_1(l_num)) > 0))) {
		jm_put_2__hSS(Basket__uget_items(this), l_id, l_num)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_remove_1__hS(Basket__uget_items(this), l_id)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func Basket__m_getTotalWeight_0(this int64) int64 {
	var l_itemsAndNumberInBasket int64 = jm_getItems_0(this)
	_ = l_itemsAndNumberInBasket
	if (jexc != 0) {
		return 0
	}
	var l_totalWeight int64 = Money__new_0()
	_ = l_totalWeight
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(l_itemsAndNumberInBasket) > 0))) {
		var l_items int64 = jm_keySet_0(l_itemsAndNumberInBasket)
		_ = l_items
		if (jexc != 0) {
			return 0
		}
		var l_product int64 = 0
		_ = l_product
		var l_weightFloat int64 = 0
		_ = l_weightFloat
		var l_itemArray int64 = jm_toArray_0(l_items)
		_ = l_itemArray
		if (jexc != 0) {
			return 0
		}
		var l_size int64 = jr_alen(l_itemArray)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N73207 bool = true
			_ = jfirst_N73207
			for {
				if (!jfirst_N73207) {
					l_index = ji((l_index + 1))
				}
				jfirst_N73207 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_product = jr_newString1(jr_aget(l_itemArray, l_index))
				if (jexc != 0) {
					break
				}
				l_weightFloat = Float__new_1(jm_getWeight_1__hS(InventoryEntity__new_0(), l_product))
				if (jexc != 0) {
					break
				}
				l_weightFloat = Float__new_1(jd2f(jd((jf(jm_floatValue_0(Basket__u_getNumberOf_1__hS(this, l_product))) * jf(jm_floatValue_0(l_weightFloat))))))
				if (jexc != 0) {
					break
				}
				jm_add_1__hS(l_totalWeight, jm_toString_0(l_weightFloat))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return jm_toString_0(l_totalWeight)
	return 0
	return 0
}
func Basket__m_getNumberOfItems_0(this int64) int64 {
	return Integer__new_1(jm_size_0(Basket__uget_items(this)))
	return 0
	return 0
}
func Basket__m_getIds_0(this int64) int64 {
	var l_set int64 = jm_keySet_0(Basket__uget_items(this))
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	return l_set
	return 0
	return 0
}
func Basket__m_getItems_0(this int64) int64 {
	return Basket__uget_items(this)
	return 0
	return 0
}
func Basket__m_getNumberOf_1__pS(this int64, p_product int64) int64 {
	var l_product int64 = p_product
	_ = l_product
	var l_numStr int64 = jm_get_1__hS(Basket__uget_items(this), l_product)
	_ = l_numStr
	if (jexc != 0) {
		return 0
	}
	return Integer__s_valueOfString_1(l_numStr)
	return 0
	return 0
}
func Basket__m_getSubTotal_0(this int64) int64 {
	var l_itemsAndNumberInBasket int64 = jm_getItems_0(this)
	_ = l_itemsAndNumberInBasket
	if (jexc != 0) {
		return 0
	}
	var l_subTotal int64 = Money__new_0()
	_ = l_subTotal
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(l_itemsAndNumberInBasket) > 0))) {
		var l_items int64 = jm_keySet_0(l_itemsAndNumberInBasket)
		_ = l_items
		if (jexc != 0) {
			return 0
		}
		var l_inventoryEntityFactory int64 = InventoryEntityFactory__s_getInstance_0()
		_ = l_inventoryEntityFactory
		if (jexc != 0) {
			return 0
		}
		var l_inventoryEntity int64 = jm_getInventoryEntityInstance_0(l_inventoryEntityFactory)
		_ = l_inventoryEntity
		if (jexc != 0) {
			return 0
		}
		var l_itemArray int64 = jm_toArray_0(l_items)
		_ = l_itemArray
		if (jexc != 0) {
			return 0
		}
		var l_size int64 = jr_alen(l_itemArray)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N74283 bool = true
			_ = jfirst_N74283
			for {
				if (!jfirst_N74283) {
					l_index = ji((l_index + 1))
				}
				jfirst_N74283 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_product int64 = jr_newString1(jr_aget(l_itemArray, l_index))
				_ = l_product
				if (jexc != 0) {
					break
				}
				var l_itemInterface int64 = jm_getItem_1__hS(l_inventoryEntity, l_product)
				_ = l_itemInterface
				if (jexc != 0) {
					break
				}
				var l_productTotal int64 = jm_getPrice_0(l_itemInterface)
				_ = l_productTotal
				if (jexc != 0) {
					break
				}
				jm_multiply_1__hI(l_productTotal, jm_intValue_0(Basket__u_getNumberOf_1__hS(this, l_product)))
				if (jexc != 0) {
					break
				}
				jm_add_1__hS(l_subTotal, jm_toString_0(l_productTotal))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_subTotal
	return 0
	return 0
}

