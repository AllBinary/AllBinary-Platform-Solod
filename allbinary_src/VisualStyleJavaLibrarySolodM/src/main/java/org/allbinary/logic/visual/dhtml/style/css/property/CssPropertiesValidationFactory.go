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
// jpackage org.allbinary.logic.visual.dhtml.style.css.property
// jclass CssPropertiesValidationFactory extends Object
var CssPropertiesValidationFactory__sinit int64 = 0
func CssPropertiesValidationFactory__clinit() int64 {
	if (CssPropertiesValidationFactory__sinit != 0) {
		return 0
	}
	CssPropertiesValidationFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CssPropertiesValidationFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CssPropertiesValidationFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertiesValidationFactory__initFields(this)
	return 0
	return 0
}
func CssPropertiesValidationFactory__new_0() int64 {
	CssPropertiesValidationFactory__clinit()
	var this int64 = jnew(jcid_CssPropertiesValidationFactory, jsize_CssPropertiesValidationFactory)
	_ = this
	CssPropertiesValidationFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssPropertiesValidationFactory__s_getInstance_1__pO(p_nodeList int64) int64 {
	CssPropertiesValidationFactory__clinit()
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_propertiesVector int64 = BasicArrayListD__new_0()
	_ = l_propertiesVector
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68124 bool = true
		_ = jfirst_N68124
		for {
			if (!jfirst_N68124) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68124 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_node), jgetf_NAME(CssPropertyData__s_getInstance_0())) == 0))) {
				var l_cssPropertyValidationInterface int64 = CssPropertyValidationFactory__s_getInstance_1__hO(l_node)
				_ = l_cssPropertyValidationInterface
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(l_propertiesVector, l_cssPropertyValidationInterface)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_propertiesVector
	return 0
	return 0
}
func CssPropertiesValidationFactory__s_getInstance_1__pO(p_hashMap int64) int64 {
	CssPropertiesValidationFactory__clinit()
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

