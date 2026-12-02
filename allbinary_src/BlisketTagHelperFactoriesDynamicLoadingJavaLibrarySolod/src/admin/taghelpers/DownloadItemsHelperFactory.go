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
// jclass DownloadItemsHelperFactory extends Object implements TagHelperFactoryInterface
var DownloadItemsHelperFactory__sinit int64 = 0
var DownloadItemsHelperFactory__sv_CLASSNAME int64 = 0
func DownloadItemsHelperFactory__sget_CLASSNAME() int64 {
	DownloadItemsHelperFactory__clinit()
	return DownloadItemsHelperFactory__sv_CLASSNAME
	return 0
}
func DownloadItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	DownloadItemsHelperFactory__clinit()
	DownloadItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var DownloadItemsHelperFactory__sv_FACTORYNAME int64 = 0
func DownloadItemsHelperFactory__sget_FACTORYNAME() int64 {
	DownloadItemsHelperFactory__clinit()
	return DownloadItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func DownloadItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	DownloadItemsHelperFactory__clinit()
	DownloadItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func DownloadItemsHelperFactory__clinit() int64 {
	if (DownloadItemsHelperFactory__sinit != 0) {
		return 0
	}
	DownloadItemsHelperFactory__sinit = 1
	Object__clinit()
	DownloadItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_3082f0c29caa, "admin.taghelpers.DownloadItemsHelper")
	DownloadItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_9e6b63edf67f, "DownloadItemsHelperFactory")
	return 0
	return 0
}
func DownloadItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func DownloadItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DownloadItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func DownloadItemsHelperFactory__new_0() int64 {
	DownloadItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_DownloadItemsHelperFactory, jsize_DownloadItemsHelperFactory)
	_ = this
	DownloadItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DownloadItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(DownloadItemsHelperFactory__uget_FACTORYNAME(this), DownloadItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_3082f0c29caa int64 = 0
var jls_9e6b63edf67f int64 = 0

