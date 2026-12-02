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
// jpackage org.allbinary.business.context.modules.storefront.statistics.inventory
// jclass StoreFrontInventoryStatistics extends Object implements StoreFrontInventoryStatisticsInterface
// jfield StoreFrontInventoryStatistics totalNumberOfItems totalInventorySaleValueMoney
var StoreFrontInventoryStatistics__sinit int64 = 0
func StoreFrontInventoryStatistics__clinit() int64 {
	if (StoreFrontInventoryStatistics__sinit != 0) {
		return 0
	}
	StoreFrontInventoryStatistics__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreFrontInventoryStatistics__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontInventoryStatistics__init_1(this int64, p_storeFrontInterface int64) int64 {
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontInventoryStatistics__initFields(this)
	StoreFrontInventoryStatistics__uset_totalInventorySaleValueMoney(this, Money__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_inventoryEntityInterface int64 = jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0())
	_ = l_inventoryEntityInterface
	if (jexc != 0) {
		return 0
	}
	var l_itemVector int64 = jm_getItems_1__hO(l_inventoryEntityInterface, l_storeFrontInterface)
	_ = l_itemVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_itemVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69906 bool = true
		_ = jfirst_N69906
		for {
			if (!jfirst_N69906) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69906 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_itemInterface int64 = jm_get_1__hI(l_itemVector, l_index)
			_ = l_itemInterface
			if (jexc != 0) {
				break
			}
			var l_numberInStock int64 = jm_intValue_0(Integer__s_valueOf_1__hU(jm_getNumber_0(l_itemInterface)))
			_ = l_numberInStock
			if (jexc != 0) {
				break
			}
			StoreFrontInventoryStatistics__uset_totalNumberOfItems(this, jladd(StoreFrontInventoryStatistics__uget_totalNumberOfItems(this), l_numberInStock))
			var l_itemPriceMoney int64 = jm_getPrice_0(l_itemInterface)
			_ = l_itemPriceMoney
			if (jexc != 0) {
				break
			}
			jm_multiply_1__hI(l_itemPriceMoney, l_numberInStock)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(StoreFrontInventoryStatistics__uget_totalInventorySaleValueMoney(this), jm_toString_0(l_itemPriceMoney))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontInventoryStatistics__new_1(p_storeFrontInterface int64) int64 {
	StoreFrontInventoryStatistics__clinit()
	var this int64 = jnew(jcid_StoreFrontInventoryStatistics, jsize_StoreFrontInventoryStatistics)
	_ = this
	StoreFrontInventoryStatistics__init_1(this, p_storeFrontInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontInventoryStatistics__m_getNumber_0(this int64) int64 {
	return Long__new_1(StoreFrontInventoryStatistics__uget_totalNumberOfItems(this))
	return 0
	return 0
}
func StoreFrontInventoryStatistics__m_getTotal_0(this int64) int64 {
	return StoreFrontInventoryStatistics__uget_totalInventorySaleValueMoney(this)
	return 0
	return 0
}
func StoreFrontInventoryStatistics__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NUMBEROFITEMS(StoreFrontInventoryStatisticsData__s_getInstance_0()), jm_toString_0(jm_getNumber_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_TOTALVALUE(StoreFrontInventoryStatisticsData__s_getInstance_0()), jm_toString_0(jm_getTotal_0(this)))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func StoreFrontInventoryStatistics__m_toVector_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func StoreFrontInventoryStatistics__m_getKey_0(this int64) int64 {
	return 0
	return 0
	return 0
}

