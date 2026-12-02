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
// jpackage org.allbinary.input.media.image.capture
// jclass CapturedBufferedImagesCacheSingleton extends Object
// jfield CapturedBufferedImagesCacheSingleton logUtil
var CapturedBufferedImagesCacheSingleton__sinit int64 = 0
var CapturedBufferedImagesCacheSingleton__sv_cacheInterface int64 = 0
func CapturedBufferedImagesCacheSingleton__sget_cacheInterface() int64 {
	CapturedBufferedImagesCacheSingleton__clinit()
	return CapturedBufferedImagesCacheSingleton__sv_cacheInterface
	return 0
}
func CapturedBufferedImagesCacheSingleton__sset_cacheInterface(v int64) int64 {
	CapturedBufferedImagesCacheSingleton__clinit()
	CapturedBufferedImagesCacheSingleton__sv_cacheInterface = v
	return v
	return 0
}
func CapturedBufferedImagesCacheSingleton__clinit() int64 {
	if (CapturedBufferedImagesCacheSingleton__sinit != 0) {
		return 0
	}
	CapturedBufferedImagesCacheSingleton__sinit = 1
	Object__clinit()
	CapturedBufferedImagesCacheSingleton__sv_cacheInterface = 0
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
	var l_instance int64 = jr_literal(&jls_0ee9a9662403, "CapturedBufferedImagesCacheSingleton")
	_ = l_instance
	for {
		jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		CapturedBufferedImagesCacheSingleton__sset_cacheInterface(CacheInterfaceFactory__s_getInstance_2__hUU((jgetf_SET(CacheTypeFactory__s_getInstance_0())), (jgetf_ONE_MINUTE_FIVE_MAX(CachePolicyFactory__s_getInstance_0()))))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSSS(l_logUtil, jgetf_END(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), l_instance, l_STATIC_BLOCK, l_e)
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
func CapturedBufferedImagesCacheSingleton__initFields(this int64) int64 {
	CapturedBufferedImagesCacheSingleton__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CapturedBufferedImagesCacheSingleton__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CapturedBufferedImagesCacheSingleton__initFields(this)
	return 0
	return 0
}
func CapturedBufferedImagesCacheSingleton__new_0() int64 {
	CapturedBufferedImagesCacheSingleton__clinit()
	var this int64 = jnew(jcid_CapturedBufferedImagesCacheSingleton, jsize_CapturedBufferedImagesCacheSingleton)
	_ = this
	CapturedBufferedImagesCacheSingleton__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CapturedBufferedImagesCacheSingleton__s_getInstance_0() int64 {
	CapturedBufferedImagesCacheSingleton__clinit()
	return CapturedBufferedImagesCacheSingleton__sget_cacheInterface()
	return 0
	return 0
}
var jls_648edae9c5f3 int64 = 0
var jls_0ee9a9662403 int64 = 0

