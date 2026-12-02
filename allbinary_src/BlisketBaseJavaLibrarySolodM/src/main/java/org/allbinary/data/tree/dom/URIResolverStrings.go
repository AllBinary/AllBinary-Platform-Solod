//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.data.tree.dom
// jclass URIResolverStrings extends Object
// jfield URIResolverStrings IMPORT_URL ATTEMPT BASE NEW_PATH NOTE URL_GLOBAL REQUIRED_EXTENSION RESOLVE
var URIResolverStrings__sinit int64 = 0
var URIResolverStrings__sv_instance int64 = 0
func URIResolverStrings__sget_instance() int64 {
	URIResolverStrings__clinit()
	return URIResolverStrings__sv_instance
	return 0
}
func URIResolverStrings__sset_instance(v int64) int64 {
	URIResolverStrings__clinit()
	URIResolverStrings__sv_instance = v
	return v
	return 0
}
func URIResolverStrings__clinit() int64 {
	if (URIResolverStrings__sinit != 0) {
		return 0
	}
	URIResolverStrings__sinit = 1
	Object__clinit()
	URIResolverStrings__sv_instance = URIResolverStrings__new_0()
	return 0
	return 0
}
func URIResolverStrings__initFields(this int64) int64 {
	URIResolverStrings__uset_IMPORT_URL(this, jr_literal(&jls_30ae3bdf5ecc, "/{import url}"))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_ATTEMPT(this, jr_literal(&jls_87eafd65773e, "attempt to use xsl:import: href="))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_BASE(this, jr_literal(&jls_5ee7c9f4189e, "\x0aBase= "))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_NEW_PATH(this, jr_literal(&jls_784e985c0904, "\x0aNew path= "))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_NOTE(this, jr_literal(&jls_60b18911e8f8, "\x0aNote: "))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_URL_GLOBAL(this, jr_literal(&jls_c049aef4549f, " is a urlglobal"))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_REQUIRED_EXTENSION(this, jr_literal(&jls_dcd11e331cec, "\x0aRequired Extension: "))
	if (jexc != 0) {
		return 0
	}
	URIResolverStrings__uset_RESOLVE(this, jr_literal(&jls_f7c5f923f188, "resolve"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func URIResolverStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return URIResolverStrings__initFields(this)
	return 0
}
func URIResolverStrings__new_0() int64 {
	URIResolverStrings__clinit()
	var this int64 = jnew(jcid_URIResolverStrings, jsize_URIResolverStrings)
	_ = this
	URIResolverStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func URIResolverStrings__s_getInstance_0() int64 {
	URIResolverStrings__clinit()
	return URIResolverStrings__sget_instance()
	return 0
	return 0
}
var jls_30ae3bdf5ecc int64 = 0
var jls_87eafd65773e int64 = 0
var jls_5ee7c9f4189e int64 = 0
var jls_784e985c0904 int64 = 0
var jls_60b18911e8f8 int64 = 0
var jls_c049aef4549f int64 = 0
var jls_dcd11e331cec int64 = 0
var jls_f7c5f923f188 int64 = 0

