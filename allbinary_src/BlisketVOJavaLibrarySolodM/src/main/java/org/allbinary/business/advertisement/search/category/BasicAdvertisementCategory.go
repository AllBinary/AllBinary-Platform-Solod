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
// jpackage org.allbinary.business.advertisement.search.category
// jclass BasicAdvertisementCategory extends Object implements AdvertisementCategoryInterface
// jfield BasicAdvertisementCategory categoryId
var BasicAdvertisementCategory__sinit int64 = 0
func BasicAdvertisementCategory__clinit() int64 {
	if (BasicAdvertisementCategory__sinit != 0) {
		return 0
	}
	BasicAdvertisementCategory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicAdvertisementCategory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicAdvertisementCategory__init_1(this int64, p_categoryId int64) int64 {
	var l_categoryId int64 = p_categoryId
	_ = l_categoryId
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicAdvertisementCategory__initFields(this)
	BasicAdvertisementCategory__uset_categoryId(this, l_categoryId)
	return 0
	return 0
}
func BasicAdvertisementCategory__new_1(p_categoryId int64) int64 {
	BasicAdvertisementCategory__clinit()
	var this int64 = jnew(jcid_BasicAdvertisementCategory, jsize_BasicAdvertisementCategory)
	_ = this
	BasicAdvertisementCategory__init_1(this, p_categoryId)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicAdvertisementCategory__m_toString_0(this int64) int64 {
	return BasicAdvertisementCategory__uget_categoryId(this)
	return 0
	return 0
}

