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
// jpackage admin.taghelpers
// jclass StoreFrontHelper extends TagHelper
// jfield StoreFrontHelper storeFrontInterface currentLocation currentHomeLocation
var StoreFrontHelper__sinit int64 = 0
func StoreFrontHelper__clinit() int64 {
	if (StoreFrontHelper__sinit != 0) {
		return 0
	}
	StoreFrontHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func StoreFrontHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontHelper__initFields(this)
	var l_storeName int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		StoreFrontHelper__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
		if (jexc != 0) {
			return 0
		}
		StoreFrontHelper__uset_currentLocation(this, jm_all_1__hS(Replace__new_2(jgetf_SPACE(CommonSeps__s_getInstance_0()), jr_literal(&jls_e349c5baf3cc, "%20")), jr_concat(jm_getCurrentHostName_0(StoreFrontHelper__uget_storeFrontInterface(this)), jm_getCurrentHostNamePath_0(StoreFrontHelper__uget_storeFrontInterface(this)))))
		if (jexc != 0) {
			return 0
		}
		StoreFrontHelper__uset_currentHomeLocation(this, jm_all_1__hS(Replace__new_2(jgetf_SPACE(CommonSeps__s_getInstance_0()), jr_literal(&jls_e349c5baf3cc, "%20")), jr_concat(jm_getCurrentHomeHostName_0(StoreFrontHelper__uget_storeFrontInterface(this)), jm_getCurrentHomeHostNamePath_0(StoreFrontHelper__uget_storeFrontInterface(this)))))
		if (jexc != 0) {
			return 0
		}
	} else {
		var l_stringUtil int64 = StringUtil__s_getInstance_0()
		_ = l_stringUtil
		if (jexc != 0) {
			return 0
		}
		StoreFrontHelper__uset_storeFrontInterface(this, StoreFront__new_0())
		if (jexc != 0) {
			return 0
		}
		StoreFrontHelper__uset_currentLocation(this, jgetf_EMPTY_STRING(l_stringUtil))
		StoreFrontHelper__uset_currentHomeLocation(this, jgetf_EMPTY_STRING(l_stringUtil))
	}
	return 0
	return 0
}
func StoreFrontHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	StoreFrontHelper__clinit()
	var this int64 = jnew(jcid_StoreFrontHelper, jsize_StoreFrontHelper)
	_ = this
	StoreFrontHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontHelper__m_getCurrentLocation_0(this int64) int64 {
	return StoreFrontHelper__uget_currentLocation(this)
	return 0
	return 0
}
func StoreFrontHelper__m_getCurrentHomeLocation_0(this int64) int64 {
	return StoreFrontHelper__uget_currentHomeLocation(this)
	return 0
	return 0
}
var jls_e349c5baf3cc int64 = 0

