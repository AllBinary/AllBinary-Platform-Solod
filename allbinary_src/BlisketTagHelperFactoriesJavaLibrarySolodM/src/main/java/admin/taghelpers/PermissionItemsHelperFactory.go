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
// jclass PermissionItemsHelperFactory extends TagHelperFactory
// jfield PermissionItemsHelperFactory logUtil
var PermissionItemsHelperFactory__sinit int64 = 0
func PermissionItemsHelperFactory__clinit() int64 {
	if (PermissionItemsHelperFactory__sinit != 0) {
		return 0
	}
	PermissionItemsHelperFactory__sinit = 1
	TagHelperFactory__clinit()
	return 0
	return 0
}
func PermissionItemsHelperFactory__initFields(this int64) int64 {
	PermissionItemsHelperFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PermissionItemsHelperFactory__init_0(this int64) int64 {
	TagHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PermissionItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func PermissionItemsHelperFactory__new_0() int64 {
	PermissionItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_PermissionItemsHelperFactory, jsize_PermissionItemsHelperFactory)
	_ = this
	PermissionItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PermissionItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	for {
		return PermissionItemsHelper__new_2(l_hashMap, l_pageContext)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PermissionItemsHelperFactory__uget_logUtil(this), jgetf_EXCEPTION(PermissionItemsHelperFactory__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(PermissionItemsHelperFactory__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

