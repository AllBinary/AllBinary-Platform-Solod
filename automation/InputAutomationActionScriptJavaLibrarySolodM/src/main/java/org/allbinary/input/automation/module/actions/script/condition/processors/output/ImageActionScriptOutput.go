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
// jclass ImageActionScriptOutput extends BasicProfileActionScriptOutput implements ImageActionScriptOutputInterface
// jfield ImageActionScriptOutput logUtil saved display imageTypes actionScriptOutputJPanel
var ImageActionScriptOutput__sinit int64 = 0
var ImageActionScriptOutput__sv_NAME int64 = 0
func ImageActionScriptOutput__sget_NAME() int64 {
	ImageActionScriptOutput__clinit()
	return ImageActionScriptOutput__sv_NAME
	return 0
}
func ImageActionScriptOutput__sset_NAME(v int64) int64 {
	ImageActionScriptOutput__clinit()
	ImageActionScriptOutput__sv_NAME = v
	return v
	return 0
}
func ImageActionScriptOutput__clinit() int64 {
	if (ImageActionScriptOutput__sinit != 0) {
		return 0
	}
	ImageActionScriptOutput__sinit = 1
	BasicProfileActionScriptOutput__clinit()
	ImageActionScriptOutput__sv_NAME = jr_literal(&jls_88353121f9ea, "Captures")
	return 0
	return 0
}
func ImageActionScriptOutput__initFields(this int64) int64 {
	ImageActionScriptOutput__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutput__uset_saved(this, 0)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutput__uset_display(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutput__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	BasicProfileActionScriptOutput__init_2(this, ImageActionScriptOutput__uget_NAME(this), l_node)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutput__initFields(this)
	jm_putF_3__hSOS(ImageActionScriptOutput__uget_logUtil(this), jgetf_START(ImageActionScriptOutput__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(ImageActionScriptOutput__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_actionNode int64 = DomSearchHelper__s_getNode_2__hSU(ImageActionScriptOutputData__sget_NAME(), jm_getChildNodes_0(l_node))
	_ = l_actionNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_actionNode != 0))) {
		var l_nodeList int64 = jm_getChildNodes_0(l_actionNode)
		_ = l_nodeList
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70459 bool = true
			_ = jfirst_N70459
			for {
				if (!jfirst_N70459) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70459 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_childNode int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_childNode
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), ImageActionScriptOutputData__sget_SAVE()) == 0))) {
					var l_booleanString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_booleanString
					if (jexc != 0) {
						break
					}
					jm_setSaved_1__hZ(this, jm_booleanValue_0(Boolean__new_1(l_booleanString)))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), ImageActionScriptOutputData__sget_DISPLAY()) == 0))) {
					var l_booleanString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_booleanString
					if (jexc != 0) {
						break
					}
					jm_setSaved_1__hZ(this, jm_booleanValue_0(Boolean__new_1(l_booleanString)))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), ImageActionScriptOutputData__sget_TYPES()) == 0))) {
					jm_setImageTypes_1__hO(this, ImageTypes__new_1(l_childNode))
					if (jexc != 0) {
						break
					}
				} else {
					jthrow(Exception__new_1(jr_literal(&jls_c73e29a8d574, "Action Script Output Unknown Node")))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_f3e6ed34537d, "Action Script Output Node Null")))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setAllowsChildren_1__hZ(this, 0)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutput__uset_actionScriptOutputJPanel(this, ImageActionScriptOutputJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutput__new_1(p_node int64) int64 {
	ImageActionScriptOutput__clinit()
	var this int64 = jnew(jcid_ImageActionScriptOutput, jsize_ImageActionScriptOutput)
	_ = this
	ImageActionScriptOutput__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutput__init_0(this int64) int64 {
	BasicProfileActionScriptOutput__init_1(this, ImageActionScriptOutput__uget_NAME(this))
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutput__initFields(this)
	jm_setImageTypes_1__hO(this, ImageTypes__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setAllowsChildren_1__hZ(this, 0)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutput__uset_actionScriptOutputJPanel(this, ImageActionScriptOutputJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutput__new_0() int64 {
	ImageActionScriptOutput__clinit()
	var this int64 = jnew(jcid_ImageActionScriptOutput, jsize_ImageActionScriptOutput)
	_ = this
	ImageActionScriptOutput__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutput__m_getActionScriptOutputJPanel_0(this int64) int64 {
	return ImageActionScriptOutput__uget_actionScriptOutputJPanel(this)
	return 0
	return 0
}
func ImageActionScriptOutput__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, ImageActionScriptOutputData__sget_DISPLAY(), jr_strOfBool(jm_isDisplay_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, ImageActionScriptOutputData__sget_SAVE(), jr_strOfBool(jm_isSaved_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ImageActionScriptOutput__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func ImageActionScriptOutput__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = BasicProfileActionScriptOutput__m_toXmlNode_1__hO(this, l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_newNode int64 = ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, ImageActionScriptOutputData__sget_NAME(), jm_toHashMap_0(this))
	_ = l_newNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_newNode, jm_toXmlNode_1__hO(jm_getImageTypes_0(this), l_document))
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_newNode)
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func ImageActionScriptOutput__m_process_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	ImageActionScriptOutputProcessor__s_process_2__hOO(this, l_frame)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutput__m_showDialog_0(this int64) int64 {
	jm_setVisible_1__hZ(jm_getCapturedImageActionJDialog_0(ImageActionScriptOutput__uget_actionScriptOutputJPanel(this)), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutput__m_isSaved_0(this int64) int64 {
	return ImageActionScriptOutput__uget_saved(this)
	return 0
	return 0
}
func ImageActionScriptOutput__m_setSaved_1__pZ(this int64, p_saved int64) int64 {
	var l_saved int64 = p_saved
	_ = l_saved
	ImageActionScriptOutput__uset_saved(this, l_saved)
	return 0
	return 0
}
func ImageActionScriptOutput__m_isDisplay_0(this int64) int64 {
	return ImageActionScriptOutput__uget_display(this)
	return 0
	return 0
}
func ImageActionScriptOutput__m_setDisplay_1__pZ(this int64, p_display int64) int64 {
	var l_display int64 = p_display
	_ = l_display
	ImageActionScriptOutput__uset_display(this, l_display)
	return 0
	return 0
}
func ImageActionScriptOutput__m_future_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e597bd73e1d9, " Is Save: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isSaved_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cf2af889a815, " Is Display: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isDisplay_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fcc3d7489d15, " "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getImageTypes_0(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func ImageActionScriptOutput__m_log_0(this int64) int64 {
	jm_putF_3__hOOS(ImageActionScriptOutput__uget_logUtil(this), jm_future_toString_0(this), this, jr_literal(&jls_8bc6a02b08ab, "log"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutput__m_getImageTypes_0(this int64) int64 {
	return ImageActionScriptOutput__uget_imageTypes(this)
	return 0
	return 0
}
func ImageActionScriptOutput__m_setImageTypes_1__pO(this int64, p_imageTypes int64) int64 {
	var l_imageTypes int64 = p_imageTypes
	_ = l_imageTypes
	ImageActionScriptOutput__uset_imageTypes(this, l_imageTypes)
	return 0
	return 0
}
var jls_88353121f9ea int64 = 0
var jls_c73e29a8d574 int64 = 0
var jls_f3e6ed34537d int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0
var jls_e597bd73e1d9 int64 = 0
var jls_cf2af889a815 int64 = 0
var jls_fcc3d7489d15 int64 = 0
var jls_8bc6a02b08ab int64 = 0

