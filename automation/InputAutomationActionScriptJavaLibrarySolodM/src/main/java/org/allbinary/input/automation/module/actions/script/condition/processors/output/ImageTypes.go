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
// jpackage org.allbinary.input.automation.module.actions.script.condition.processors.output
// jclass ImageTypes extends Object
// jfield ImageTypes vector
var ImageTypes__sinit int64 = 0
func ImageTypes__clinit() int64 {
	if (ImageTypes__sinit != 0) {
		return 0
	}
	ImageTypes__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageTypes__initFields(this int64) int64 {
	ImageTypes__uset_vector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageTypes__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageTypes__initFields(this)
	return 0
	return 0
}
func ImageTypes__new_0() int64 {
	ImageTypes__clinit()
	var this int64 = jnew(jcid_ImageTypes, jsize_ImageTypes)
	_ = this
	ImageTypes__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageTypes__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageTypes__initFields(this)
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68504 bool = true
		_ = jfirst_N68504
		for {
			if (!jfirst_N68504) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68504 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_childNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_childNode
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), ImageActionScriptOutputData__sget_TYPE()) == 0))) {
				var l_nextImageTypeString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
				_ = l_nextImageTypeString
				if (jexc != 0) {
					break
				}
				jm_add_1__hU(jm_getVector_0(this), InputImageType__s_getInstance_1__hS(l_nextImageTypeString))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_literal(&jls_92191a4f3130, "ImageTypes Unknown Node")))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageTypes__new_1(p_node int64) int64 {
	ImageTypes__clinit()
	var this int64 = jnew(jcid_ImageTypes, jsize_ImageTypes)
	_ = this
	ImageTypes__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageTypes__s_valueOf_1__pA(p_anyType int64) int64 {
	ImageTypes__clinit()
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_imageTypes int64 = ImageTypes__new_0()
	_ = l_imageTypes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68932 bool = true
		_ = jfirst_N68932
		for {
			if (!jfirst_N68932) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68932 = false
			if (!jt(jb((l_index < jr_alen(l_anyType))))) {
				break
			}
			var l_imageType int64 = InputImageType__s_getInstance_1__hO(jr_aget(l_anyType, l_index))
			_ = l_imageType
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(jm_getVector_0(l_imageTypes), l_imageType)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_imageTypes
	return 0
	return 0
}
func ImageTypes__m_getVector_0(this int64) int64 {
	return ImageTypes__uget_vector(this)
	return 0
	return 0
}
func ImageTypes__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_newNode int64 = jm_createElement_1__hS(l_document, ImageActionScriptOutputData__sget_TYPES())
	_ = l_newNode
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(ImageTypes__uget_vector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69369 bool = true
		_ = jfirst_N69369
		for {
			if (!jfirst_N69369) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69369 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_imageType int64 = jm_get_1__hI(ImageTypes__uget_vector(this), l_index)
			_ = l_imageType
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_newNode, ModDomHelper__s_createTextNode_3__hOSS(l_document, ImageActionScriptOutputData__sget_TYPE(), jm_getName_0(l_imageType)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_newNode
	return 0
	return 0
}
func ImageTypes__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3d6dd811e1a1, "ImageTypes: "))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(ImageTypes__uget_vector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69789 bool = true
		_ = jfirst_N69789
		for {
			if (!jfirst_N69789) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69789 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_imageType int64 = jm_get_1__hI(ImageTypes__uget_vector(this), l_index)
			_ = l_imageType
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(l_imageType))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ji((l_size - 1))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50ad1c011bfe, ", "))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_92191a4f3130 int64 = 0
var jls_3d6dd811e1a1 int64 = 0
var jls_50ad1c011bfe int64 = 0

