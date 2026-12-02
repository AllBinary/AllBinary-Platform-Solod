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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile.actions
// jclass GenericProfileAction extends Object implements DomNodeInterface
// jfield GenericProfileAction logUtil name genericProfileActionScript genericProfileActionJPanel
var GenericProfileAction__sinit int64 = 0
func GenericProfileAction__clinit() int64 {
	if (GenericProfileAction__sinit != 0) {
		return 0
	}
	GenericProfileAction__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func GenericProfileAction__initFields(this int64) int64 {
	GenericProfileAction__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileAction__init_2(this int64, p_genericProfileActionJPanel int64, p_node int64) int64 {
	var l_genericProfileActionJPanel int64 = p_genericProfileActionJPanel
	_ = l_genericProfileActionJPanel
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileAction__initFields(this)
	var l_actionNameNode int64 = DomSearchHelper__s_getNode_2__hSU(GenericProfileActionData__sget_NAME(), jm_getChildNodes_0(l_node))
	_ = l_actionNameNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_actionNameNode != 0))) {
		GenericProfileAction__uset_name(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_actionNameNode))
		if (jexc != 0) {
			return 0
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_2ab5cd6fd166, "Profile Action Name Node Null")))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setGenericProfileActionScript_1__hO(this, GenericProfileActionScript__new_2(GenericProfileAction__uget_genericProfileActionJPanel(this), l_node))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileAction__new_2(p_genericProfileActionJPanel int64, p_node int64) int64 {
	GenericProfileAction__clinit()
	var this int64 = jnew(jcid_GenericProfileAction, jsize_GenericProfileAction)
	_ = this
	GenericProfileAction__init_2(this, p_genericProfileActionJPanel, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileAction__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileAction__initFields(this)
	GenericProfileAction__uset_name(this, l_name)
	jm_setGenericProfileActionScript_1__hO(this, GenericProfileActionScript__new_1(GenericProfileAction__uget_genericProfileActionJPanel(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileAction__new_1(p_name int64) int64 {
	GenericProfileAction__clinit()
	var this int64 = jnew(jcid_GenericProfileAction, jsize_GenericProfileAction)
	_ = this
	GenericProfileAction__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileAction__m_getName_0(this int64) int64 {
	return GenericProfileAction__uget_name(this)
	return 0
	return 0
}
func GenericProfileAction__m_setName_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	GenericProfileAction__uset_name(this, l_name)
	return 0
	return 0
}
func GenericProfileAction__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, GenericProfileActionData__sget_NAME(), GenericProfileAction__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(GenericProfileAction__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func GenericProfileAction__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, GenericProfileActionData__sget_NAME(), jm_toHashMap_0(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(GenericProfileAction__u_getGenericProfileActionScript_0(this), l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func GenericProfileAction__m_getGenericProfileActionScript_0(this int64) int64 {
	return GenericProfileAction__uget_genericProfileActionScript(this)
	return 0
	return 0
}
func GenericProfileAction__m_setGenericProfileActionScript_1__pO(this int64, p_genericProfileActionScript int64) int64 {
	var l_genericProfileActionScript int64 = p_genericProfileActionScript
	_ = l_genericProfileActionScript
	GenericProfileAction__uset_genericProfileActionScript(this, l_genericProfileActionScript)
	return 0
	return 0
}
var jls_2ab5cd6fd166 int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0

