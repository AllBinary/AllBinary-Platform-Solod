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
// jclass MouseActionScriptInput extends BasicProfileActionScriptInput implements MouseActionScriptInputInterface
// jfield MouseActionScriptInput logUtil point buttons mouseActionScriptInputJPanel
var MouseActionScriptInput__sinit int64 = 0
var MouseActionScriptInput__sv_NAME int64 = 0
func MouseActionScriptInput__sget_NAME() int64 {
	MouseActionScriptInput__clinit()
	return MouseActionScriptInput__sv_NAME
	return 0
}
func MouseActionScriptInput__sset_NAME(v int64) int64 {
	MouseActionScriptInput__clinit()
	MouseActionScriptInput__sv_NAME = v
	return v
	return 0
}
func MouseActionScriptInput__clinit() int64 {
	if (MouseActionScriptInput__sinit != 0) {
		return 0
	}
	MouseActionScriptInput__sinit = 1
	BasicProfileActionScriptInput__clinit()
	MouseActionScriptInput__sv_NAME = jr_literal(&jls_d5a2fa626914, "Mouse")
	return 0
	return 0
}
func MouseActionScriptInput__initFields(this int64) int64 {
	MouseActionScriptInput__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MouseActionScriptInput__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	BasicProfileActionScriptInput__init_2(this, MouseActionScriptInput__uget_NAME(this), l_node)
	if (jexc != 0) {
		return 0
	}
	MouseActionScriptInput__initFields(this)
	jm_putF_3__hSOS(MouseActionScriptInput__uget_logUtil(this), jgetf_START(MouseActionScriptInput__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(MouseActionScriptInput__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	MouseActionScriptInput__uset_point(this, Point__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_actionNode int64 = DomSearchHelper__s_getNode_2__hSU(MouseActionScriptInputData__sget_NAME(), jm_getChildNodes_0(l_node))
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
			var jfirst_N70923 bool = true
			_ = jfirst_N70923
			for {
				if (!jfirst_N70923) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70923 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_childNode int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_childNode
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), MouseActionScriptInputData__sget_BUTTONS()) == 0))) {
					var l_buttons int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_buttons
					if (jexc != 0) {
						break
					}
					jm_setButtonClicks_1__hI(this, jm_intValue_0(Integer__s_valueOfString_1(l_buttons)))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), MouseActionScriptInputData__sget_MOVE()) == 0))) {
					var l_mouseXNode int64 = DomSearchHelper__s_getNode_2__hSU(MouseActionScriptInputData__sget_MOVE_X(), jm_getChildNodes_0(l_childNode))
					_ = l_mouseXNode
					if (jexc != 0) {
						break
					}
					var l_mouseXString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_mouseXNode)
					_ = l_mouseXString
					if (jexc != 0) {
						break
					}
					var l_mouseXInteger int64 = Integer__s_valueOfString_1(l_mouseXString)
					_ = l_mouseXInteger
					if (jexc != 0) {
						break
					}
					var l_mouseYNode int64 = DomSearchHelper__s_getNode_2__hSU(MouseActionScriptInputData__sget_MOVE_Y(), jm_getChildNodes_0(l_childNode))
					_ = l_mouseYNode
					if (jexc != 0) {
						break
					}
					var l_mouseYString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_mouseYNode)
					_ = l_mouseYString
					if (jexc != 0) {
						break
					}
					var l_mouseYInteger int64 = Integer__s_valueOfString_1(l_mouseYString)
					_ = l_mouseYInteger
					if (jexc != 0) {
						break
					}
					var l_newPoint int64 = Point__new_2(jm_intValue_0(l_mouseXInteger), jm_intValue_0(l_mouseYInteger))
					_ = l_newPoint
					if (jexc != 0) {
						break
					}
					jm_setPoint_1__hO(this, l_newPoint)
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
	MouseActionScriptInput__uset_mouseActionScriptInputJPanel(this, MouseActionScriptInputJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MouseActionScriptInput__new_1(p_node int64) int64 {
	MouseActionScriptInput__clinit()
	var this int64 = jnew(jcid_MouseActionScriptInput, jsize_MouseActionScriptInput)
	_ = this
	MouseActionScriptInput__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MouseActionScriptInput__init_0(this int64) int64 {
	BasicProfileActionScriptInput__init_1(this, MouseActionScriptInput__uget_NAME(this))
	if (jexc != 0) {
		return 0
	}
	MouseActionScriptInput__initFields(this)
	MouseActionScriptInput__uset_point(this, Point__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setAllowsChildren_1__hZ(this, 0)
	if (jexc != 0) {
		return 0
	}
	MouseActionScriptInput__uset_mouseActionScriptInputJPanel(this, MouseActionScriptInputJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MouseActionScriptInput__new_0() int64 {
	MouseActionScriptInput__clinit()
	var this int64 = jnew(jcid_MouseActionScriptInput, jsize_MouseActionScriptInput)
	_ = this
	MouseActionScriptInput__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MouseActionScriptInput__m_setPoint_1__pO(this int64, p_point int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	MouseActionScriptInput__uset_point(this, l_point)
	return 0
	return 0
}
func MouseActionScriptInput__m_getPoint_0(this int64) int64 {
	return MouseActionScriptInput__uget_point(this)
	return 0
	return 0
}
func MouseActionScriptInput__m_getButtonClicks_0(this int64) int64 {
	return MouseActionScriptInput__uget_buttons(this)
	return 0
	return 0
}
func MouseActionScriptInput__m_setButtonClicks_1__pI(this int64, p_buttons int64) int64 {
	var l_buttons int64 = p_buttons
	_ = l_buttons
	MouseActionScriptInput__uset_buttons(this, l_buttons)
	return 0
	return 0
}
func MouseActionScriptInput__m_showDialog_0(this int64) int64 {
	jm_setVisible_1__hZ(jm_getMouseActionJDialog_0(MouseActionScriptInput__uget_mouseActionScriptInputJPanel(this)), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MouseActionScriptInput__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, MouseActionScriptInputData__sget_BUTTONS(), jr_strOfLong(jm_getButtonClicks_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(MouseActionScriptInput__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func MouseActionScriptInput__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = BasicProfileActionScriptInput__m_toXmlNode_1__hO(this, l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_mouseNode int64 = ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, MouseActionScriptInputData__sget_NAME(), jm_toHashMap_0(this))
	_ = l_mouseNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_mouseNode)
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, MouseActionScriptInputData__sget_MOVE_X(), jr_strOfLong(jgetf_x(jm_getPoint_0(this))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, MouseActionScriptInputData__sget_MOVE_Y(), jr_strOfLong(jgetf_y(jm_getPoint_0(this))))
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_mouseNode, ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, MouseActionScriptInputData__sget_MOVE(), l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func MouseActionScriptInput__m_process_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	MouseInputAutomationProcessor__s_process_1__hO(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MouseActionScriptInput__m_log_0(this int64) int64 {
	var l_buttonStringBuffer int64 = StringMaker__new_0()
	_ = l_buttonStringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_buttonStringBuffer, jr_literal(&jls_73dd3a162ce2, "1: "))
	if (jexc != 0) {
		return 0
	}
	var l_booleanFactory int64 = BooleanFactory__s_getInstance_0()
	_ = l_booleanFactory
	if (jexc != 0) {
		return 0
	}
	if jt(jb(((((jm_getButtonClicks_0(this) & InputEvent__sget_BUTTON1_MASK()))) != 0))) {
		jm_append_1__hS(l_buttonStringBuffer, jgetf_TRUE_STRING(l_booleanFactory))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_append_1__hS(l_buttonStringBuffer, jgetf_FALSE_STRING(l_booleanFactory))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_buttonStringBuffer, jr_literal(&jls_992dd3509cdb, " 2: "))
	if (jexc != 0) {
		return 0
	}
	if jt(jb(((((jm_getButtonClicks_0(this) & InputEvent__sget_BUTTON2_MASK()))) != 0))) {
		jm_append_1__hS(l_buttonStringBuffer, jgetf_TRUE_STRING(l_booleanFactory))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_append_1__hS(l_buttonStringBuffer, jgetf_FALSE_STRING(l_booleanFactory))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_buttonStringBuffer, jr_literal(&jls_9bcd9dd5a10d, " 3: "))
	if (jexc != 0) {
		return 0
	}
	if jt(jb(((((jm_getButtonClicks_0(this) & InputEvent__sget_BUTTON3_MASK()))) != 0))) {
		jm_append_1__hS(l_buttonStringBuffer, jgetf_TRUE_STRING(l_booleanFactory))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_append_1__hS(l_buttonStringBuffer, jgetf_FALSE_STRING(l_booleanFactory))
		if (jexc != 0) {
			return 0
		}
	}
	jm_putF_3__hSOS(MouseActionScriptInput__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_1dc7ba46abe6, "Input Type: "), jm_getName_0(jm_getInputRobotInterface_0(this))), jr_literal(&jls_db1ff20464e2, " Point: ")), jr_strOf(jm_getPoint_0(this))), jr_literal(&jls_df741634d461, " Buttons Clicked: ")), jm_toString_0(l_buttonStringBuffer)), this, jr_literal(&jls_8bc6a02b08ab, "log"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_d5a2fa626914 int64 = 0
var jls_c2ca55609da9 int64 = 0
var jls_18b0138e634b int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0
var jls_73dd3a162ce2 int64 = 0
var jls_992dd3509cdb int64 = 0
var jls_9bcd9dd5a10d int64 = 0
var jls_1dc7ba46abe6 int64 = 0
var jls_db1ff20464e2 int64 = 0
var jls_df741634d461 int64 = 0
var jls_8bc6a02b08ab int64 = 0

