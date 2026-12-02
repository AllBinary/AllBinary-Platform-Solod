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
// jclass InventoryColumnUtil extends Object
// jfield InventoryColumnUtil logUtil basicItemData
var InventoryColumnUtil__sinit int64 = 0
var InventoryColumnUtil__sv_instance int64 = 0
func InventoryColumnUtil__sget_instance() int64 {
	InventoryColumnUtil__clinit()
	return InventoryColumnUtil__sv_instance
	return 0
}
func InventoryColumnUtil__sset_instance(v int64) int64 {
	InventoryColumnUtil__clinit()
	InventoryColumnUtil__sv_instance = v
	return v
	return 0
}
func InventoryColumnUtil__clinit() int64 {
	if (InventoryColumnUtil__sinit != 0) {
		return 0
	}
	InventoryColumnUtil__sinit = 1
	Object__clinit()
	InventoryColumnUtil__sv_instance = InventoryColumnUtil__new_0()
	return 0
	return 0
}
func InventoryColumnUtil__initFields(this int64) int64 {
	InventoryColumnUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InventoryColumnUtil__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryColumnUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InventoryColumnUtil__initFields(this)
	return 0
}
func InventoryColumnUtil__new_0() int64 {
	InventoryColumnUtil__clinit()
	var this int64 = jnew(jcid_InventoryColumnUtil, jsize_InventoryColumnUtil)
	_ = this
	InventoryColumnUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryColumnUtil__s_getInstance_0() int64 {
	InventoryColumnUtil__clinit()
	return InventoryColumnUtil__sget_instance()
	return 0
	return 0
}
func InventoryColumnUtil__m_getColumnWhereLike_3__pOSS(this int64, p_inventoryEntity int64, p_category int64, p_column int64) int64 {
	var l_inventoryEntity int64 = p_inventoryEntity
	_ = l_inventoryEntity
	var l_category int64 = p_category
	_ = l_category
	var l_column int64 = p_column
	_ = l_column
	jm_putF_3__hSOS(InventoryColumnUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_3aedc01adc6e, "Start Category: "), l_category), this, jr_literal(&jls_36cf10cc25be, "getKeywords"))
	if (jexc != 0) {
		return 0
	}
	var l_keywords int64 = BasicArrayListD__new_0()
	_ = l_keywords
	if (jexc != 0) {
		return 0
	}
	var l_vectorOfHashMaps int64 = jm_getAllRows_0(l_inventoryEntity)
	_ = l_vectorOfHashMaps
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vectorOfHashMaps)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71716 bool = true
		_ = jfirst_N71716
		for {
			if (!jfirst_N71716) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71716 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_hashMap int64 = jm_get_1__hI(l_vectorOfHashMaps, l_index)
			_ = l_hashMap
			if (jexc != 0) {
				break
			}
			var l_categoryName int64 = jm_get_1__hS(l_hashMap, jgetf_CATEGORY(InventoryColumnUtil__uget_basicItemData(this)))
			_ = l_categoryName
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_categoryName))) && jt(jm_startsWith_1__hS(l_categoryName, l_category))))) {
				jm_add_1__hU(l_keywords, jm_get_1__hS(l_hashMap, l_column))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_keywords
	return 0
	return 0
}
var jls_3aedc01adc6e int64 = 0
var jls_36cf10cc25be int64 = 0

