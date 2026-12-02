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
// jpackage org.allbinary.input.automation.actions.script.condition.processors.input
// jclass KeyboardActionScriptInput extends BasicProfileActionScriptInput implements KeyboardActionScriptInputInterface
// jfield KeyboardActionScriptInput logUtil keyArray keyboardActionScriptInputJPanel press release delayBetweenKeys
var KeyboardActionScriptInput__sinit int64 = 0
var KeyboardActionScriptInput__sv_NAME int64 = 0
func KeyboardActionScriptInput__sget_NAME() int64 {
	KeyboardActionScriptInput__clinit()
	return KeyboardActionScriptInput__sv_NAME
	return 0
}
func KeyboardActionScriptInput__sset_NAME(v int64) int64 {
	KeyboardActionScriptInput__clinit()
	KeyboardActionScriptInput__sv_NAME = v
	return v
	return 0
}
func KeyboardActionScriptInput__clinit() int64 {
	if (KeyboardActionScriptInput__sinit != 0) {
		return 0
	}
	KeyboardActionScriptInput__sinit = 1
	BasicProfileActionScriptInput__clinit()
	KeyboardActionScriptInput__sv_NAME = jr_literal(&jls_b744a284c825, "Keyboard")
	return 0
	return 0
}
func KeyboardActionScriptInput__initFields(this int64) int64 {
	KeyboardActionScriptInput__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInput__uset_keyArray(this, jr_aput(jr_newArray(1), 0, KeySingletonFactory__s_getInstance_1__hU(AwtKeyEvent__sget_VK_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	BasicProfileActionScriptInput__init_2(this, KeyboardActionScriptInput__uget_NAME(this), l_node)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInput__initFields(this)
	jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jgetf_START(KeyboardActionScriptInput__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(KeyboardActionScriptInput__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_actionNode int64 = DomSearchHelper__s_getNode_2__hSU(KeyboardActionScriptInputData__sget_NAME(), jm_getChildNodes_0(l_node))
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
		var l_vector int64 = BasicArrayListD__new_0()
		_ = l_vector
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71479 bool = true
			_ = jfirst_N71479
			for {
				if (!jfirst_N71479) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71479 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_childNode int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_childNode
				if (jexc != 0) {
					break
				}
				if jt(jm_startsWith_1__hS(jm_getNodeName_0(l_childNode), KeyboardActionScriptInputData__sget_KEY())) {
					var l_keyString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_keyString
					if (jexc != 0) {
						break
					}
					jm_add_1__hU(l_vector, Integer__s_valueOfString_1(l_keyString))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), KeyboardActionScriptInputData__sget_DELAY_BETWEEN_KEYS()) == 0))) {
					var l_time int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_time
					if (jexc != 0) {
						break
					}
					jm_setDelayBetweenKeys_1__hI(this, jm_intValue_0(Integer__s_valueOfString_1(l_time)))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), KeyboardActionScriptInputData__sget_PRESS()) == 0))) {
					var l_value int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_value
					if (jexc != 0) {
						break
					}
					jm_setPress_1__hU(this, Boolean__s_valueOf_1__hS(l_value))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), KeyboardActionScriptInputData__sget_RELEASE()) == 0))) {
					var l_value int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_value
					if (jexc != 0) {
						break
					}
					jm_setRelease_1__hU(this, Boolean__s_valueOf_1__hS(l_value))
					if (jexc != 0) {
						break
					}
				} else {
					jthrow(Exception__new_1(jr_literal(&jls_c2ca55609da9, "Action Script Input Unknown Node")))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		jm_setKeyArray_1__hA(this, jm_toArrayType_1__hA(l_vector, jr_newArray(jm_size_0(l_vector))))
		if (jexc != 0) {
			return 0
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_18b0138e634b, "Action Script Input Node Null")))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setAllowsChildren_1__hZ(this, 0)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jnot(jm_isPress_0(this))) && jt(jnot(jm_isRelease_0(this)))))) {
		jm_setNormal_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	KeyboardActionScriptInput__uset_keyboardActionScriptInputJPanel(this, KeyboardActionScriptInputJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__new_1(p_node int64) int64 {
	KeyboardActionScriptInput__clinit()
	var this int64 = jnew(jcid_KeyboardActionScriptInput, jsize_KeyboardActionScriptInput)
	_ = this
	KeyboardActionScriptInput__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInput__init_0(this int64) int64 {
	BasicProfileActionScriptInput__init_1(this, KeyboardActionScriptInput__uget_NAME(this))
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInput__initFields(this)
	if jt(jb((jt(jnot(jm_isPress_0(this))) && jt(jnot(jm_isRelease_0(this)))))) {
		jm_setNormal_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	jm_setAllowsChildren_1__hZ(this, 0)
	if (jexc != 0) {
		return 0
	}
	jm_setTime_1__hI(this, 120)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInput__uset_keyboardActionScriptInputJPanel(this, KeyboardActionScriptInputJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__new_0() int64 {
	KeyboardActionScriptInput__clinit()
	var this int64 = jnew(jcid_KeyboardActionScriptInput, jsize_KeyboardActionScriptInput)
	_ = this
	KeyboardActionScriptInput__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInput__m_getDelayBetweenKeys_0(this int64) int64 {
	return KeyboardActionScriptInput__uget_delayBetweenKeys(this)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_setDelayBetweenKeys_1__pI(this int64, p_delayBetweenKeys int64) int64 {
	var l_delayBetweenKeys int64 = p_delayBetweenKeys
	_ = l_delayBetweenKeys
	KeyboardActionScriptInput__uset_delayBetweenKeys(this, l_delayBetweenKeys)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_isPress_0(this int64) int64 {
	return KeyboardActionScriptInput__uget_press(this)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_setPress_1__pZ(this int64, p_press int64) int64 {
	var l_press int64 = p_press
	_ = l_press
	KeyboardActionScriptInput__uset_press(this, l_press)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_isRelease_0(this int64) int64 {
	return KeyboardActionScriptInput__uget_release(this)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_setRelease_1__pZ(this int64, p_release int64) int64 {
	var l_release int64 = p_release
	_ = l_release
	KeyboardActionScriptInput__uset_release(this, l_release)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_isNormal_0(this int64) int64 {
	return jb((jt(jm_isRelease_0(this)) && jt(jm_isPress_0(this))))
	return 0
	return 0
}
func KeyboardActionScriptInput__m_setNormal_0(this int64) int64 {
	jm_setPress_1__hZ(this, 1)
	if (jexc != 0) {
		return 0
	}
	jm_setRelease_1__hZ(this, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__m_getKeyArray_0(this int64) int64 {
	return KeyboardActionScriptInput__uget_keyArray(this)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_setKeyArray_1__pA(this int64, p_keyArray int64) int64 {
	var l_keyArray int64 = p_keyArray
	_ = l_keyArray
	if jt(jb((l_keyArray != 0))) {
		jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), jr_strOfLong(jr_alen(l_keyArray))), this, jr_literal(&jls_ff60a665fc1d, "setKeyArray"))
		if (jexc != 0) {
			return 0
		}
	}
	KeyboardActionScriptInput__uset_keyArray(this, l_keyArray)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_showDialog_0(this int64) int64 {
	jm_setVisible_1__hZ(jm_getKeyActionJDialog_0(KeyboardActionScriptInput__uget_keyboardActionScriptInputJPanel(this)), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__m_getText_0(this int64) int64 {
	return jm_getText_1__hA(this, jm_getKeyArray_0(this))
	return 0
	return 0
}
func KeyboardActionScriptInput__m_setText_1__pS(this int64, p_text int64) int64 {
	var l_text int64 = p_text
	_ = l_text
	jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), l_text), this, jr_literal(&jls_58ca64b8166a, "setText"))
	if (jexc != 0) {
		return 0
	}
	var l_integerArray int64 = jm_integerArrayValue_1__hS(this, l_text)
	_ = l_integerArray
	if (jexc != 0) {
		return 0
	}
	jm_setKeyArray_1__hA(this, l_integerArray)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__s_getText_1__pA(p_integerArray int64) int64 {
	KeyboardActionScriptInput__clinit()
	var l_integerArray int64 = p_integerArray
	_ = l_integerArray
	var l_index int64 = 0
	_ = l_index
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	for jt(jb((l_index < jr_alen(l_integerArray)))) {
		var l_nextInteger int64 = jr_aget(l_integerArray, l_index)
		_ = l_nextInteger
		if (jexc != 0) {
			break
		}
		if jt(KeyUtil__s_isNormallyDisplayed_1__hO(l_nextInteger)) {
			jm_append_1__hU(l_stringBuffer, AwtKeyEvent__s_getKeyText_1__hO(l_nextInteger))
			if (jexc != 0) {
				break
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_ac6fc171197d, "&#"), jr_strOf(l_nextInteger)), jr_literal(&jls_23b60981aab9, ";")))
			if (jexc != 0) {
				break
			}
		}
		l_index = ji((l_index + 1))
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func KeyboardActionScriptInput__m_integerArrayValue_1__pS(this int64, p_text int64) int64 {
	var l_text int64 = p_text
	_ = l_text
	jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), l_text), this, jr_literal(&jls_69265e499c36, "integerArrayValue"))
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_index int64 = 0
	_ = l_index
	for jt(jb((l_index < jm_length_0(l_text)))) {
		var l_aChar int64 = jm_charAt_1__hI(l_text, l_index)
		_ = l_aChar
		if (jexc != 0) {
			break
		}
		if jt(jb((l_aChar == 38))) {
			if jt(jb((jm_charAt_1__hI(l_text, ji((l_index + 1))) == 35))) {
				var l_endIndex int64 = String__m_indexOfChar_2(l_text, 59, ji((l_index + 1)))
				_ = l_endIndex
				if (jexc != 0) {
					break
				}
				if jt(jb((l_endIndex != ((-1))))) {
					var l_nextCharString int64 = jm_substring_2__hII(l_text, ji((l_index + 2)), l_endIndex)
					_ = l_nextCharString
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jr_concat(jr_concat(jgetf_NEXT(CommonLabels__s_getInstance_0()), jr_literal(&jls_e2b0401329e6, " Char String: ")), l_nextCharString), this, jr_literal(&jls_69265e499c36, "integerArrayValue"))
					if (jexc != 0) {
						break
					}
					jm_add_1__hU(l_vector, Integer__s_valueOfString_1(jm_substring_2__hII(l_nextCharString, l_index, jm_length_0(l_nextCharString))))
					if (jexc != 0) {
						break
					}
					l_index = ji((ji((l_index + jm_length_0(l_nextCharString))) + 3))
					if (jexc != 0) {
						break
					}
					continue
				}
			}
		}
		jm_add_1__hU(l_vector, jm_get_1__hS(KeySingletonFactory__s_getHashtable_0(), jr_strOfChar(l_aChar)))
		if (jexc != 0) {
			break
		}
		l_index = ji((l_index + 1))
	}
	if (jexc != 0) {
		return 0
	}
	var l_integerArray int64 = jm_toArrayType_1__hA(l_vector, jr_newArray(jm_size_0(l_vector)))
	_ = l_integerArray
	if (jexc != 0) {
		return 0
	}
	return l_integerArray
	return 0
	return 0
}
func KeyboardActionScriptInput__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75165 bool = true
		_ = jfirst_N75165
		for {
			if (!jfirst_N75165) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75165 = false
			if (!jt(jb((l_index < jr_alen(jm_getKeyArray_0(this)))))) {
				break
			}
			jm_put_2__hSS(l_hashMap, jr_concat(KeyboardActionScriptInputData__sget_KEY(), jr_strOfLong(l_index)), jr_strOfLong(jr_aget(jm_getKeyArray_0(this), l_index)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, KeyboardActionScriptInputData__sget_DELAY_BETWEEN_KEYS(), jr_strOfLong(jm_getDelayBetweenKeys_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, KeyboardActionScriptInputData__sget_PRESS(), jr_strOfBool(jm_isPress_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, KeyboardActionScriptInputData__sget_RELEASE(), jr_strOfBool(jm_isRelease_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func KeyboardActionScriptInput__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = BasicProfileActionScriptInput__m_toXmlNode_1__hO(this, l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, KeyboardActionScriptInputData__sget_NAME(), jm_toHashMap_0(this)))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func KeyboardActionScriptInput__m_process_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	KeyboardInputAutomationProcessor__s_process_1__hO(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__m_log_0(this int64) int64 {
	jm_putF_3__hSOS(KeyboardActionScriptInput__uget_logUtil(this), jm_toString_0(this), this, jr_literal(&jls_8bc6a02b08ab, "log"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInput__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BasicProfileActionScriptInput__m_toString_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4b76ca064962, " Text: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getText_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_564a8b188b3e, " isPress: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isPress_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ca2d0cfeb0ce, " isRelease: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isRelease_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3cdfa492b020, " Between Key Delay: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getDelayBetweenKeys_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_b744a284c825 int64 = 0
var jls_c2ca55609da9 int64 = 0
var jls_18b0138e634b int64 = 0
var jls_ff60a665fc1d int64 = 0
var jls_58ca64b8166a int64 = 0
var jls_ac6fc171197d int64 = 0
var jls_23b60981aab9 int64 = 0
var jls_69265e499c36 int64 = 0
var jls_e2b0401329e6 int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0
var jls_8bc6a02b08ab int64 = 0
var jls_4b76ca064962 int64 = 0
var jls_564a8b188b3e int64 = 0
var jls_ca2d0cfeb0ce int64 = 0
var jls_3cdfa492b020 int64 = 0

