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
// jpackage org.allbinary.business.context.modules.storefront
// jclass StoreFrontsData extends Object
// jfield StoreFrontsData TYPE RETAIL SUBSCRIPTION AUCTION NEWS BLOG FORUM
var StoreFrontsData__sinit int64 = 0
var StoreFrontsData__sv_instance int64 = 0
func StoreFrontsData__sget_instance() int64 {
	StoreFrontsData__clinit()
	return StoreFrontsData__sv_instance
	return 0
}
func StoreFrontsData__sset_instance(v int64) int64 {
	StoreFrontsData__clinit()
	StoreFrontsData__sv_instance = v
	return v
	return 0
}
func StoreFrontsData__clinit() int64 {
	if (StoreFrontsData__sinit != 0) {
		return 0
	}
	StoreFrontsData__sinit = 1
	Object__clinit()
	StoreFrontsData__sv_instance = StoreFrontsData__new_0()
	return 0
	return 0
}
func StoreFrontsData__initFields(this int64) int64 {
	StoreFrontsData__uset_TYPE(this, jr_literal(&jls_7312a37f4b6f, "STOREFRONTS_TYPE"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsData__uset_RETAIL(this, jr_literal(&jls_4d88b724c632, "STOREFRONTS_RETAIL"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsData__uset_SUBSCRIPTION(this, jr_literal(&jls_815f7bcb84fe, "STOREFRONTS_SUBSCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsData__uset_AUCTION(this, jr_literal(&jls_8e658ec1ff6b, "STOREFRONTS_AUCTION"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsData__uset_NEWS(this, jr_literal(&jls_5c9d1df16ddf, "STOREFRONTS_NEWS"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsData__uset_BLOG(this, jr_literal(&jls_7f065908bfa5, "STOREFRONTS_BLOG"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsData__uset_FORUM(this, jr_literal(&jls_f14d11338d60, "STOREFRONTS_FORUM"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return StoreFrontsData__initFields(this)
	return 0
}
func StoreFrontsData__new_0() int64 {
	StoreFrontsData__clinit()
	var this int64 = jnew(jcid_StoreFrontsData, jsize_StoreFrontsData)
	_ = this
	StoreFrontsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontsData__s_getInstance_0() int64 {
	StoreFrontsData__clinit()
	return StoreFrontsData__sget_instance()
	return 0
	return 0
}
var jls_7312a37f4b6f int64 = 0
var jls_4d88b724c632 int64 = 0
var jls_815f7bcb84fe int64 = 0
var jls_8e658ec1ff6b int64 = 0
var jls_5c9d1df16ddf int64 = 0
var jls_7f065908bfa5 int64 = 0
var jls_f14d11338d60 int64 = 0

