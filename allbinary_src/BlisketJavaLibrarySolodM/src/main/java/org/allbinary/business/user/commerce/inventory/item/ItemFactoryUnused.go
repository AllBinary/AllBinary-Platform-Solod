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
// jclass ItemFactoryUnused extends Object
var ItemFactoryUnused__sinit int64 = 0
func ItemFactoryUnused__clinit() int64 {
	if (ItemFactoryUnused__sinit != 0) {
		return 0
	}
	ItemFactoryUnused__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ItemFactoryUnused__initFields(this int64) int64 {
	return 0
	return 0
}
func ItemFactoryUnused__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ItemFactoryUnused__initFields(this)
	return 0
	return 0
}
func ItemFactoryUnused__new_0() int64 {
	ItemFactoryUnused__clinit()
	var this int64 = jnew(jcid_ItemFactoryUnused, jsize_ItemFactoryUnused)
	_ = this
	ItemFactoryUnused__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ItemFactoryUnused__s_getInstance_1__pO(p_hashMap int64) int64 {
	ItemFactoryUnused__clinit()
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	return Item__new_1(l_hashMap)
	return 0
	return 0
}
func ItemFactoryUnused__s_getInstance_1__pO(p_request int64) int64 {
	ItemFactoryUnused__clinit()
	var l_request int64 = p_request
	_ = l_request
	return Item__new_1(jm_toHashMap_0(RequestParams__new_1(l_request)))
	return 0
	return 0
}

