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
// jpackage org.allbinary.logic.visual.dhtml.style.css
// jclass CssElementsValidationFactory extends Object
var CssElementsValidationFactory__sinit int64 = 0
func CssElementsValidationFactory__clinit() int64 {
	if (CssElementsValidationFactory__sinit != 0) {
		return 0
	}
	CssElementsValidationFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CssElementsValidationFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CssElementsValidationFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssElementsValidationFactory__initFields(this)
	return 0
	return 0
}
func CssElementsValidationFactory__new_0() int64 {
	CssElementsValidationFactory__clinit()
	var this int64 = jnew(jcid_CssElementsValidationFactory, jsize_CssElementsValidationFactory)
	_ = this
	CssElementsValidationFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssElementsValidationFactory__s_getInstance_1__pO(p_cssElementStyleNodeList int64) int64 {
	CssElementsValidationFactory__clinit()
	var l_cssElementStyleNodeList int64 = p_cssElementStyleNodeList
	_ = l_cssElementStyleNodeList
	var l_styles int64 = BasicArrayListD__new_0()
	_ = l_styles
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_cssElementStyleNodeList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_cssElementStyleNode int64 = 0
	_ = l_cssElementStyleNode
	var l_cssValidationInterface int64 = 0
	_ = l_cssValidationInterface
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68173 bool = true
		_ = jfirst_N68173
		for {
			if (!jfirst_N68173) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68173 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_cssElementStyleNode = jm_get_1__hI(l_cssElementStyleNodeList, l_index)
			if (jexc != 0) {
				break
			}
			l_cssValidationInterface = CssElementValidationFactory__s_getInstance_1__hO(l_cssElementStyleNode)
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_styles, l_cssValidationInterface)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_styles
	return 0
	return 0
}
func CssElementsValidationFactory__s_getInstance_1__pO(p_hashMap int64) int64 {
	CssElementsValidationFactory__clinit()
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_styles int64 = BasicArrayListD__new_0()
	_ = l_styles
	if (jexc != 0) {
		return 0
	}
	return l_styles
	return 0
	return 0
}

