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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile.actions.script
// jclass GenericProfileActionScript extends DefaultMutableTreeNode implements ProfileActionScriptNodeInterface
// jfield GenericProfileActionScript logUtil commonStrings genericProfileActionJPanel profileActionConditionInterfaceVector
var GenericProfileActionScript__sinit int64 = 0
var GenericProfileActionScript__sv_NAME int64 = 0
func GenericProfileActionScript__sget_NAME() int64 {
	GenericProfileActionScript__clinit()
	return GenericProfileActionScript__sv_NAME
	return 0
}
func GenericProfileActionScript__sset_NAME(v int64) int64 {
	GenericProfileActionScript__clinit()
	GenericProfileActionScript__sv_NAME = v
	return v
	return 0
}
func GenericProfileActionScript__clinit() int64 {
	if (GenericProfileActionScript__sinit != 0) {
		return 0
	}
	GenericProfileActionScript__sinit = 1
	DefaultMutableTreeNode__clinit()
	GenericProfileActionScript__sv_NAME = jr_literal(&jls_33fa08652d1c, "Root")
	return 0
	return 0
}
func GenericProfileActionScript__initFields(this int64) int64 {
	GenericProfileActionScript__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionScript__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionScript__init_2(this int64, p_genericProfileActionJPanel int64, p_node int64) int64 {
	var l_genericProfileActionJPanel int64 = p_genericProfileActionJPanel
	_ = l_genericProfileActionJPanel
	var l_node int64 = p_node
	_ = l_node
	DefaultMutableTreeNode__init_1(this, GenericProfileActionScript__uget_NAME(this))
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionScript__initFields(this)
	GenericProfileActionScript__uset_genericProfileActionJPanel(this, l_genericProfileActionJPanel)
	jm_setProfileActionConditionInterfaceVector_1__hO(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_actionScriptNode int64 = DomSearchHelper__s_getNode_2__hSU(GenericProfileActionData__sget_SCRIPT(), jm_getChildNodes_0(l_node))
	_ = l_actionScriptNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_actionScriptNode != 0))) {
		var l_nodeList int64 = jm_getChildNodes_0(l_actionScriptNode)
		_ = l_nodeList
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70421 bool = true
			_ = jfirst_N70421
			for {
				if (!jfirst_N70421) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70421 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_actionConditionNode int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_actionConditionNode
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_getNodeType_0(l_actionConditionNode) == Node__sget_ELEMENT_NODE()))) {
					jm_addCondition_1__hU(this, ProfileActionScriptConditionFactory__s_getInstance_1__hO(l_actionConditionNode))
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
		jthrow(Exception__new_1(jr_literal(&jls_e5eb5d4aa18f, "Profile Action Script Node Null")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericProfileActionScript__new_2(p_genericProfileActionJPanel int64, p_node int64) int64 {
	GenericProfileActionScript__clinit()
	var this int64 = jnew(jcid_GenericProfileActionScript, jsize_GenericProfileActionScript)
	_ = this
	GenericProfileActionScript__init_2(this, p_genericProfileActionJPanel, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionScript__init_1(this int64, p_genericProfileActionJPanel int64) int64 {
	var l_genericProfileActionJPanel int64 = p_genericProfileActionJPanel
	_ = l_genericProfileActionJPanel
	DefaultMutableTreeNode__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionScript__initFields(this)
	GenericProfileActionScript__uset_genericProfileActionJPanel(this, l_genericProfileActionJPanel)
	jm_setProfileActionConditionInterfaceVector_1__hO(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionScript__new_1(p_genericProfileActionJPanel int64) int64 {
	GenericProfileActionScript__clinit()
	var this int64 = jnew(jcid_GenericProfileActionScript, jsize_GenericProfileActionScript)
	_ = this
	GenericProfileActionScript__init_1(this, p_genericProfileActionJPanel)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionScript__m_addCondition_1__pO(this int64, p_profileActionScriptNodeInterface int64) int64 {
	var l_profileActionScriptNodeInterface int64 = p_profileActionScriptNodeInterface
	_ = l_profileActionScriptNodeInterface
	jm_putF_3__hSOS(GenericProfileActionScript__uget_logUtil(this), jgetf_START(GenericProfileActionScript__uget_commonStrings(this)), this, jr_literal(&jls_3131f58a025c, "addCondition"))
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
func GenericProfileActionScript__m_removeCondition_1__pO(this int64, p_profileActionScriptNodeInterface int64) int64 {
	var l_profileActionScriptNodeInterface int64 = p_profileActionScriptNodeInterface
	_ = l_profileActionScriptNodeInterface
	jm_putF_3__hSOS(GenericProfileActionScript__uget_logUtil(this), jgetf_START(GenericProfileActionScript__uget_commonStrings(this)), this, jr_literal(&jls_12d0ee9f67a6, "removeCondition"))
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
func GenericProfileActionScript__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(GenericProfileActionScript__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func GenericProfileActionScript__m_getProfileActionConditionInterfaceVector_0(this int64) int64 {
	return GenericProfileActionScript__uget_profileActionConditionInterfaceVector(this)
	return 0
	return 0
}
func GenericProfileActionScript__m_setProfileActionConditionInterfaceVector_1__pO(this int64, p_profileActionConditionInterfaceVector int64) int64 {
	var l_profileActionConditionInterfaceVector int64 = p_profileActionConditionInterfaceVector
	_ = l_profileActionConditionInterfaceVector
	GenericProfileActionScript__uset_profileActionConditionInterfaceVector(this, l_profileActionConditionInterfaceVector)
	return 0
	return 0
}
func GenericProfileActionScript__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, GenericProfileActionData__sget_SCRIPT())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getProfileActionConditionInterfaceVector_0(this)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71570 bool = true
		_ = jfirst_N71570
		for {
			if (!jfirst_N71570) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71570 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_profileActionConditionInterface int64 = jm_get_1__hI(l_vector, l_index)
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
	return l_node
	return 0
	return 0
}
var jls_33fa08652d1c int64 = 0
var jls_e5eb5d4aa18f int64 = 0
var jls_3131f58a025c int64 = 0
var jls_12d0ee9f67a6 int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0

