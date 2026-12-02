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
// jpackage views.admin.inventory.listings
// jclass ProductListingFactory extends Object
var ProductListingFactory__sinit int64 = 0
func ProductListingFactory__clinit() int64 {
	if (ProductListingFactory__sinit != 0) {
		return 0
	}
	ProductListingFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ProductListingFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ProductListingFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ProductListingFactory__initFields(this)
	return 0
	return 0
}
func ProductListingFactory__new_0() int64 {
	ProductListingFactory__clinit()
	var this int64 = jnew(jcid_ProductListingFactory, jsize_ProductListingFactory)
	_ = this
	ProductListingFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProductListingFactory__s_getInstance_1__pO(p_searchRequest int64) int64 {
	ProductListingFactory__clinit()
	var l_searchRequest int64 = p_searchRequest
	_ = l_searchRequest
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return ProductListing__new_1(l_searchRequest)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_3e2543a5fa51, "ProductListingFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_3e2543a5fa51 int64 = 0

