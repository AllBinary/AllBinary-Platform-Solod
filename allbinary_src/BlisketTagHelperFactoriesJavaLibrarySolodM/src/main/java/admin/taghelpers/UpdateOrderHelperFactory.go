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
// jclass UpdateOrderHelperFactory extends TagHelperFactory
// jfield UpdateOrderHelperFactory logUtil
var UpdateOrderHelperFactory__sinit int64 = 0
func UpdateOrderHelperFactory__clinit() int64 {
	if (UpdateOrderHelperFactory__sinit != 0) {
		return 0
	}
	UpdateOrderHelperFactory__sinit = 1
	TagHelperFactory__clinit()
	return 0
	return 0
}
func UpdateOrderHelperFactory__initFields(this int64) int64 {
	UpdateOrderHelperFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UpdateOrderHelperFactory__init_0(this int64) int64 {
	TagHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UpdateOrderHelperFactory__initFields(this)
	return 0
	return 0
}
func UpdateOrderHelperFactory__new_0() int64 {
	UpdateOrderHelperFactory__clinit()
	var this int64 = jnew(jcid_UpdateOrderHelperFactory, jsize_UpdateOrderHelperFactory)
	_ = this
	UpdateOrderHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UpdateOrderHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	for {
		return UpdateOrderHelper__new_2(l_hashMap, l_pageContext)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UpdateOrderHelperFactory__uget_logUtil(this), jgetf_EXCEPTION(UpdateOrderHelperFactory__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(UpdateOrderHelperFactory__uget_commonStrings(this)), l_e)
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

