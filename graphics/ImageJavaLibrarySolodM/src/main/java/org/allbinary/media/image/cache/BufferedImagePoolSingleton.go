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
// jpackage org.allbinary.media.image.cache
// jclass BufferedImagePoolSingleton extends Object
var BufferedImagePoolSingleton__sinit int64 = 0
var BufferedImagePoolSingleton__sv_poolInterface int64 = 0
func BufferedImagePoolSingleton__sget_poolInterface() int64 {
	BufferedImagePoolSingleton__clinit()
	return BufferedImagePoolSingleton__sv_poolInterface
	return 0
}
func BufferedImagePoolSingleton__sset_poolInterface(v int64) int64 {
	BufferedImagePoolSingleton__clinit()
	BufferedImagePoolSingleton__sv_poolInterface = v
	return v
	return 0
}
func BufferedImagePoolSingleton__clinit() int64 {
	if (BufferedImagePoolSingleton__sinit != 0) {
		return 0
	}
	BufferedImagePoolSingleton__sinit = 1
	Object__clinit()
	BufferedImagePoolSingleton__sv_poolInterface = 0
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
	var l_instance int64 = jr_literal(&jls_64c4e5bf4c31, "BufferedImagePoolSingleton")
	_ = l_instance
	for {
		jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		BufferedImagePoolSingleton__sset_poolInterface(PoolInterfaceFactory__s_getInstance_3__hOUU(BufferedImageCacheableFactory__new_0(), jgetf_VECTOR_POOL(PoolTypeFactory__s_getInstance_0()), jgetf_MAX_TIME_THOUSAND_MAX(CachePolicyFactory__s_getInstance_0())))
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
func BufferedImagePoolSingleton__initFields(this int64) int64 {
	return 0
	return 0
}
func BufferedImagePoolSingleton__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BufferedImagePoolSingleton__initFields(this)
	return 0
	return 0
}
func BufferedImagePoolSingleton__new_0() int64 {
	BufferedImagePoolSingleton__clinit()
	var this int64 = jnew(jcid_BufferedImagePoolSingleton, jsize_BufferedImagePoolSingleton)
	_ = this
	BufferedImagePoolSingleton__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BufferedImagePoolSingleton__s_getInstance_0() int64 {
	BufferedImagePoolSingleton__clinit()
	return BufferedImagePoolSingleton__sget_poolInterface()
	return 0
	return 0
}
var jls_648edae9c5f3 int64 = 0
var jls_64c4e5bf4c31 int64 = 0

