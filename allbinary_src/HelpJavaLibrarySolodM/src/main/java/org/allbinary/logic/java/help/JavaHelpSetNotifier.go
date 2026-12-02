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
// jpackage org.allbinary.logic.java.help
// jclass JavaHelpSetNotifier extends Object
var JavaHelpSetNotifier__sinit int64 = 0
var JavaHelpSetNotifier__sv_vector int64 = 0
func JavaHelpSetNotifier__sget_vector() int64 {
	JavaHelpSetNotifier__clinit()
	return JavaHelpSetNotifier__sv_vector
	return 0
}
func JavaHelpSetNotifier__sset_vector(v int64) int64 {
	JavaHelpSetNotifier__clinit()
	JavaHelpSetNotifier__sv_vector = v
	return v
	return 0
}
func JavaHelpSetNotifier__clinit() int64 {
	if (JavaHelpSetNotifier__sinit != 0) {
		return 0
	}
	JavaHelpSetNotifier__sinit = 1
	Object__clinit()
	JavaHelpSetNotifier__sv_vector = BasicArrayListD__new_0()
	return 0
	return 0
}
func JavaHelpSetNotifier__initFields(this int64) int64 {
	return 0
	return 0
}
func JavaHelpSetNotifier__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	JavaHelpSetNotifier__initFields(this)
	return 0
	return 0
}
func JavaHelpSetNotifier__new_0() int64 {
	JavaHelpSetNotifier__clinit()
	var this int64 = jnew(jcid_JavaHelpSetNotifier, jsize_JavaHelpSetNotifier)
	_ = this
	JavaHelpSetNotifier__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func JavaHelpSetNotifier__s_get_0() int64 {
	JavaHelpSetNotifier__clinit()
	return JavaHelpSetNotifier__sget_vector()
	return 0
	return 0
}
func JavaHelpSetNotifier__s_isNotified_1__pO(p_helpSet int64) int64 {
	JavaHelpSetNotifier__clinit()
	var l_helpSet int64 = p_helpSet
	_ = l_helpSet
	var l_isNotified int64 = 0
	_ = l_isNotified
	var l_url int64 = jm_getHelpSetURL_0(l_helpSet)
	_ = l_url
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(JavaHelpSetNotifier__sget_vector())
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_urlArray int64 = jm_toArray_0(JavaHelpSetNotifier__sget_vector())
	_ = l_urlArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N67186 bool = true
		_ = jfirst_N67186
		for {
			if (!jfirst_N67186) {
				l_i = ji((l_i + 1))
			}
			jfirst_N67186 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_nextURL int64 = jr_aget(l_urlArray, l_i)
			_ = l_nextURL
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_toString_0(l_url), jm_toString_0(l_nextURL)) == 0))) {
				l_isNotified = 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(JavaHelpSetNotifier__sget_vector(), l_url)
	if (jexc != 0) {
		return 0
	}
	return l_isNotified
	return 0
	return 0
}

