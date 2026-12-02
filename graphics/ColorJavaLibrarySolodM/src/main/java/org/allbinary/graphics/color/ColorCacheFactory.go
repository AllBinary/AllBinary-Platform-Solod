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
// jpackage org.allbinary.graphics.color
// jclass ColorCacheFactory extends Object
var ColorCacheFactory__sinit int64 = 0
var ColorCacheFactory__sv_cacheInterface int64 = 0
func ColorCacheFactory__sget_cacheInterface() int64 {
	ColorCacheFactory__clinit()
	return ColorCacheFactory__sv_cacheInterface
	return 0
}
func ColorCacheFactory__sset_cacheInterface(v int64) int64 {
	ColorCacheFactory__clinit()
	ColorCacheFactory__sv_cacheInterface = v
	return v
	return 0
}
func ColorCacheFactory__clinit() int64 {
	if (ColorCacheFactory__sinit != 0) {
		return 0
	}
	ColorCacheFactory__sinit = 1
	Object__clinit()
	ColorCacheFactory__sv_cacheInterface = 0
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_STATIC_BLOCK int64 = jr_literal(&jls_648edae9c5f3, "Static Block")
	_ = l_STATIC_BLOCK
	for {
		jm_putF_3__hSUS(l_logUtil, jgetf_START(l_commonStrings), jr_literal(&jls_a89d3b8403d9, "ColorCacheFactory"), l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		ColorCacheFactory__sset_cacheInterface(AutomaticCacheInterfaceFactory__s_getInstance_3__hOUU(ColorCacheableFactory__new_0(), jgetf_CACHE(CacheTypeFactory__s_getInstance_0()), jgetf_THIRTY_MINUTES_TEN_THOUSAND_MAX(CachePolicyFactory__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSUS(l_logUtil, jgetf_END(l_commonStrings), jr_literal(&jls_a89d3b8403d9, "ColorCacheFactory"), l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSUSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_a89d3b8403d9, "ColorCacheFactory"), l_STATIC_BLOCK, l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorCacheFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ColorCacheFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorCacheFactory__initFields(this)
	return 0
	return 0
}
func ColorCacheFactory__new_0() int64 {
	ColorCacheFactory__clinit()
	var this int64 = jnew(jcid_ColorCacheFactory, jsize_ColorCacheFactory)
	_ = this
	ColorCacheFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ColorCacheFactory__s_getInstance_0() int64 {
	ColorCacheFactory__clinit()
	return ColorCacheFactory__sget_cacheInterface()
	return 0
	return 0
}
var jls_648edae9c5f3 int64 = 0
var jls_a89d3b8403d9 int64 = 0

