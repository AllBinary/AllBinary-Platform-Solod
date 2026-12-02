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
// jpackage org.allbinary.input.automation.actions.script.condition
// jclass BasicProfileActionScriptCondition extends ProfileActionScriptItem implements ProfileActionScriptConditionInterface
// jfield BasicProfileActionScriptCondition logUtil profileActionProcessorInterfaceVector profileActionConditionInterfaceVector
var BasicProfileActionScriptCondition__sinit int64 = 0
func BasicProfileActionScriptCondition__clinit() int64 {
	if (BasicProfileActionScriptCondition__sinit != 0) {
		return 0
	}
	BasicProfileActionScriptCondition__sinit = 1
	ProfileActionScriptItem__clinit()
	return 0
	return 0
}
func BasicProfileActionScriptCondition__initFields(this int64) int64 {
	BasicProfileActionScriptCondition__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__init_2(this int64, p_label int64, p_node int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	var l_node int64 = p_node
	_ = l_node
	ProfileActionScriptItem__init_2(this, l_label, l_node)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptCondition__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72305 bool = true
		_ = jfirst_N72305
		for {
			if (!jfirst_N72305) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72305 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_actionItemNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_actionItemNode
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getNodeType_0(l_actionItemNode) == Node__sget_ELEMENT_NODE()))) {
				if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_actionItemNode), GenericProfileActionScriptConditionData__sget_NAME()) == 0))) {
					jm_addCondition_1__hU(this, ProfileActionScriptConditionFactory__s_getInstance_1__hO(l_actionItemNode))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_actionItemNode), GenericProfileActionScriptInputData__sget_NAME()) == 0))) {
					jm_addProcessor_1__hU(this, ProfileActionScriptInputFactory__s_getInstance_1__hO(l_actionItemNode))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_actionItemNode), GenericProfileActionScriptOutputData__sget_NAME()) == 0))) {
					jm_addProcessor_1__hU(this, ProfileActionScriptOutputFactory__s_getInstance_1__hO(l_actionItemNode))
					if (jexc != 0) {
						break
					}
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
func BasicProfileActionScriptCondition__new_2(p_label int64, p_node int64) int64 {
	BasicProfileActionScriptCondition__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptCondition, jsize_BasicProfileActionScriptCondition)
	_ = this
	BasicProfileActionScriptCondition__init_2(this, p_label, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptCondition__m_addProcessorNodes_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72930 bool = true
		_ = jfirst_N72930
		for {
			if (!jfirst_N72930) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72930 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_processorActionItemNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_processorActionItemNode
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_processorActionItemNode), GenericProfileActionScriptInputData__sget_NAME()) == 0))) {
				jm_addProcessor_1__hU(this, ProfileActionScriptInputFactory__s_getInstance_1__hO(l_processorActionItemNode))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_processorActionItemNode), GenericProfileActionScriptOutputData__sget_NAME()) == 0))) {
				jm_addProcessor_1__hU(this, ProfileActionScriptOutputFactory__s_getInstance_1__hO(l_processorActionItemNode))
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
func BasicProfileActionScriptCondition__init_1(this int64, p_label int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	ProfileActionScriptItem__init_1(this, l_label)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptCondition__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__new_1(p_label int64) int64 {
	BasicProfileActionScriptCondition__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptCondition, jsize_BasicProfileActionScriptCondition)
	_ = this
	BasicProfileActionScriptCondition__init_1(this, p_label)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptCondition__m_init_0(this int64) int64 {
	jm_setProfileActionProcessorInterfaceVector_1__hO(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setProfileActionConditionInterfaceVector_1__hO(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getJPopupMenu_0(this), jm_getConditionJPopupMenu_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getJPopupMenu_0(this), jm_getInputJPopupMenu_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getJPopupMenu_0(this), jm_getOutputJPopupMenu_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_getConditionJPopupMenu_0(this int64) int64 {
	var l_jMenu int64 = JMenu__new_1(BasicProfileActionScriptCondition__uget_NEW_CONDITION(this))
	_ = l_jMenu
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemColorAt int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_COLOR_AT(this))
	_ = l_jMenuItemColorAt
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemAlways int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_ALWAYS(this))
	_ = l_jMenuItemAlways
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemTimeInterval int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_TIME_INTERVAL(this))
	_ = l_jMenuItemTimeInterval
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemColorAt, this)
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemAlways, this)
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemTimeInterval, this)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemColorAt)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemAlways)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemTimeInterval)
	if (jexc != 0) {
		return 0
	}
	return l_jMenu
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_getInputJPopupMenu_0(this int64) int64 {
	var l_jMenu int64 = JMenu__new_1(BasicProfileActionScriptCondition__uget_NEW_INPUT(this))
	_ = l_jMenu
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemKey int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_KEY_INPUT(this))
	_ = l_jMenuItemKey
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemMouse int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_MOUSE_INPUT(this))
	_ = l_jMenuItemMouse
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemJoystick int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_JOYSTICK_INPUT(this))
	_ = l_jMenuItemJoystick
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemKey, this)
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemMouse, this)
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemJoystick, this)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemKey)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemMouse)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemJoystick)
	if (jexc != 0) {
		return 0
	}
	return l_jMenu
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_getOutputJPopupMenu_0(this int64) int64 {
	var l_jMenu int64 = JMenu__new_1(BasicProfileActionScriptCondition__uget_NEW_OUTPUT(this))
	_ = l_jMenu
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemImage int64 = JMenuItem__new_1(BasicProfileActionScriptCondition__uget_NEW_IMAGE_OUTPUT(this))
	_ = l_jMenuItemImage
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemImage, this)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_jMenu, l_jMenuItemImage)
	if (jexc != 0) {
		return 0
	}
	return l_jMenu
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_addProcessor_1__pO(this int64, p_profileActionProcessorInterface int64) int64 {
	var l_profileActionProcessorInterface int64 = p_profileActionProcessorInterface
	_ = l_profileActionProcessorInterface
	jm_putF_3__hSOS(BasicProfileActionScriptCondition__uget_logUtil(this), jgetf_START(BasicProfileActionScriptCondition__uget_commonStrings(this)), this, jr_literal(&jls_b812ed752ac0, "addInput"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getProfileActionProcessorInterfaceVector_0(this), l_profileActionProcessorInterface)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(this, l_profileActionProcessorInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_removeProcessor_1__pO(this int64, p_profileActionProcessorInterface int64) int64 {
	var l_profileActionProcessorInterface int64 = p_profileActionProcessorInterface
	_ = l_profileActionProcessorInterface
	jm_putF_3__hSOS(BasicProfileActionScriptCondition__uget_logUtil(this), jgetf_START(BasicProfileActionScriptCondition__uget_commonStrings(this)), this, jr_literal(&jls_77ceb5421c52, "removeInput"))
	if (jexc != 0) {
		return 0
	}
	jm_remove_1__hO(jm_getProfileActionProcessorInterfaceVector_0(this), l_profileActionProcessorInterface)
	if (jexc != 0) {
		return 0
	}
	jm_remove_1__hO(this, l_profileActionProcessorInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_removeCondition_1__pO(this int64, p_profileActionScriptNodeInterface int64) int64 {
	var l_profileActionScriptNodeInterface int64 = p_profileActionScriptNodeInterface
	_ = l_profileActionScriptNodeInterface
	jm_putF_3__hSOS(BasicProfileActionScriptCondition__uget_logUtil(this), jgetf_START(BasicProfileActionScriptCondition__uget_commonStrings(this)), this, jr_literal(&jls_12d0ee9f67a6, "removeCondition"))
	if (jexc != 0) {
		return 0
	}
	jm_remove_1__hO(jm_getProfileActionConditionInterfaceVector_0(this), l_profileActionScriptNodeInterface)
	if (jexc != 0) {
		return 0
	}
	jm_remove_1__hO(this, l_profileActionScriptNodeInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_addCondition_1__pO(this int64, p_profileActionScriptNodeInterface int64) int64 {
	var l_profileActionScriptNodeInterface int64 = p_profileActionScriptNodeInterface
	_ = l_profileActionScriptNodeInterface
	jm_putF_3__hSOS(BasicProfileActionScriptCondition__uget_logUtil(this), jgetf_START(BasicProfileActionScriptCondition__uget_commonStrings(this)), this, jr_literal(&jls_3131f58a025c, "addCondition"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getProfileActionConditionInterfaceVector_0(this), l_profileActionScriptNodeInterface)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(this, l_profileActionScriptNodeInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, GenericProfileActionScriptConditionData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_profileActionConditionInterfaceVector int64 = jm_getProfileActionConditionInterfaceVector_0(this)
	_ = l_profileActionConditionInterfaceVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_profileActionConditionInterfaceVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75417 bool = true
		_ = jfirst_N75417
		for {
			if (!jfirst_N75417) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75417 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_profileActionConditionInterface int64 = jm_get_1__hI(l_profileActionConditionInterfaceVector, l_index)
			_ = l_profileActionConditionInterface
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_profileActionConditionInterface, l_document))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_profileActionProcessorInterfaceVector int64 = jm_getProfileActionProcessorInterfaceVector_0(this)
	_ = l_profileActionProcessorInterfaceVector
	if (jexc != 0) {
		return 0
	}
	var l_size2 int64 = jm_size_0(l_profileActionProcessorInterfaceVector)
	_ = l_size2
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75698 bool = true
		_ = jfirst_N75698
		for {
			if (!jfirst_N75698) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75698 = false
			if (!jt(jb((l_index < l_size2)))) {
				break
			}
			var l_profileActionProcessorInterface int64 = jm_get_1__hI(l_profileActionProcessorInterfaceVector, l_index)
			_ = l_profileActionProcessorInterface
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_profileActionProcessorInterface, l_document))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_getProfileActionConditionInterfaceVector_0(this int64) int64 {
	return BasicProfileActionScriptCondition__uget_profileActionConditionInterfaceVector(this)
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_setProfileActionConditionInterfaceVector_1__pO(this int64, p_profileActionConditionInterfaceVector int64) int64 {
	var l_profileActionConditionInterfaceVector int64 = p_profileActionConditionInterfaceVector
	_ = l_profileActionConditionInterfaceVector
	BasicProfileActionScriptCondition__uset_profileActionConditionInterfaceVector(this, l_profileActionConditionInterfaceVector)
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_actionPerformed_1__pO(this int64, p_actionEvent int64) int64 {
	var l_actionEvent int64 = p_actionEvent
	_ = l_actionEvent
	for {
		ProfileActionScriptItem__m_actionPerformed_1__hO(this, l_actionEvent)
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_DELETE(this)) == 0))) {
			if jt(jb(jisa(jclass(jm_getParent_0(this)), jcid_ProfileActionScriptNodeInterface))) {
				var l_profileActionScriptNodeInterface int64 = jm_getParent_0(this)
				_ = l_profileActionScriptNodeInterface
				if (jexc != 0) {
					break
				}
				jm_removeCondition_1__hO(l_profileActionScriptNodeInterface, this)
				if (jexc != 0) {
					break
				}
				jm_updateJTree_0(jm_getJTreeInterface_0(JTreeInterfaceFactory__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
			}
		} else if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_NEW_COLOR_AT(this)) == 0))) {
			jm_addCondition_1__hO(this, ColorAtActionScriptCondition__new_0())
			if (jexc != 0) {
				break
			}
			jm_updateTree_0(this)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_NEW_ALWAYS(this)) == 0))) {
			jm_addCondition_1__hO(this, AlwaysActionScriptCondition__new_0())
			if (jexc != 0) {
				break
			}
			jm_updateTree_0(this)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_NEW_TIME_INTERVAL(this)) == 0))) {
			jm_addCondition_1__hO(this, TimeIntervalActionScriptCondition__new_0())
			if (jexc != 0) {
				break
			}
			jm_updateTree_0(this)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_NEW_KEY_INPUT(this)) == 0))) {
			jm_addProcessor_1__hO(this, KeyboardActionScriptInput__new_0())
			if (jexc != 0) {
				break
			}
			jm_updateTree_0(this)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_NEW_MOUSE_INPUT(this)) == 0))) {
			jm_addProcessor_1__hO(this, MouseActionScriptInput__new_0())
			if (jexc != 0) {
				break
			}
			jm_updateTree_0(this)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptCondition__uget_NEW_IMAGE_OUTPUT(this)) == 0))) {
			jm_addProcessor_1__hO(this, ImageActionScriptOutput__new_0())
			if (jexc != 0) {
				break
			}
			jm_updateTree_0(this)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(BasicProfileActionScriptCondition__uget_logUtil(this), jr_literal(&jls_679348fd6db8, "Error"), this, jr_literal(&jls_a7192f89a503, "actionPerformed"), l_e)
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
func BasicProfileActionScriptCondition__m_getProfileActionProcessorInterfaceVector_0(this int64) int64 {
	return BasicProfileActionScriptCondition__uget_profileActionProcessorInterfaceVector(this)
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_setProfileActionProcessorInterfaceVector_1__pO(this int64, p_profileActionProcessorInterfaceVector int64) int64 {
	var l_profileActionProcessorInterfaceVector int64 = p_profileActionProcessorInterfaceVector
	_ = l_profileActionProcessorInterfaceVector
	BasicProfileActionScriptCondition__uset_profileActionProcessorInterfaceVector(this, l_profileActionProcessorInterfaceVector)
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_updateTree_0(this int64) int64 {
	jm_updateJTree_0(jm_getJTreeInterface_0(JTreeInterfaceFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_treePath int64 = TreePath__new_1(this)
	_ = l_treePath
	if (jexc != 0) {
		return 0
	}
	jm_expandPath_1__hO(jm_getActionScriptJTree_0(jm_getJTreeInterface_0(JTreeInterfaceFactory__s_getInstance_0())), l_treePath)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_shouldProcess_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_profileActionConditionInterfaceVector int64 = jm_getProfileActionConditionInterfaceVector_0(this)
	_ = l_profileActionConditionInterfaceVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_profileActionConditionInterfaceVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N77408 bool = true
		_ = jfirst_N77408
		for {
			if (!jfirst_N77408) {
				l_index = ji((l_index + 1))
			}
			jfirst_N77408 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_profileActionScriptConditionInterface int64 = jm_get_1__hI(l_profileActionConditionInterfaceVector, l_index)
			_ = l_profileActionScriptConditionInterface
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_shouldProcess_1__hO(l_profileActionScriptConditionInterface, l_frame))) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
func BasicProfileActionScriptCondition__m_process_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	jm_putF_3__hSOS(BasicProfileActionScriptCondition__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_b14e1dc1c207, "Start - Processing ")), jm_size_0(jm_getProfileActionProcessorInterfaceVector_0(this))), jr_literal(&jls_a06d02f2edb5, " inputs"))), this, jgetf_PROCESS(BasicProfileActionScriptCondition__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_profileActionProcessorInterfaceVector int64 = jm_getProfileActionProcessorInterfaceVector_0(this)
	_ = l_profileActionProcessorInterfaceVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_profileActionProcessorInterfaceVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N77883 bool = true
		_ = jfirst_N77883
		for {
			if (!jfirst_N77883) {
				l_index = ji((l_index + 1))
			}
			jfirst_N77883 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_profileActionScriptProcessorInterface int64 = jm_get_1__hI(l_profileActionProcessorInterfaceVector, l_index)
			_ = l_profileActionScriptProcessorInterface
			if (jexc != 0) {
				break
			}
			jm_process_1__hO(l_profileActionScriptProcessorInterface, l_frame)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_b812ed752ac0 int64 = 0
var jls_77ceb5421c52 int64 = 0
var jls_12d0ee9f67a6 int64 = 0
var jls_3131f58a025c int64 = 0
var jls_679348fd6db8 int64 = 0
var jls_a7192f89a503 int64 = 0
var jls_b14e1dc1c207 int64 = 0
var jls_a06d02f2edb5 int64 = 0

