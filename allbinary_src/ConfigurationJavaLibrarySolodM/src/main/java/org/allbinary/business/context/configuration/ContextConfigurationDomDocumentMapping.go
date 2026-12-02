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
// jpackage org.allbinary.business.context.configuration
// jclass ContextConfigurationDomDocumentMapping extends Object implements DomDocumentMappingInterface
// jfield ContextConfigurationDomDocumentMapping contextConfigurationInterface
var ContextConfigurationDomDocumentMapping__sinit int64 = 0
func ContextConfigurationDomDocumentMapping__clinit() int64 {
	if (ContextConfigurationDomDocumentMapping__sinit != 0) {
		return 0
	}
	ContextConfigurationDomDocumentMapping__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ContextConfigurationDomDocumentMapping__initFields(this int64) int64 {
	return 0
	return 0
}
func ContextConfigurationDomDocumentMapping__init_1(this int64, p_contextConfigurationInterface int64) int64 {
	var l_contextConfigurationInterface int64 = p_contextConfigurationInterface
	_ = l_contextConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ContextConfigurationDomDocumentMapping__initFields(this)
	ContextConfigurationDomDocumentMapping__uset_contextConfigurationInterface(this, l_contextConfigurationInterface)
	return 0
	return 0
}
func ContextConfigurationDomDocumentMapping__new_1(p_contextConfigurationInterface int64) int64 {
	ContextConfigurationDomDocumentMapping__clinit()
	var this int64 = jnew(jcid_ContextConfigurationDomDocumentMapping, jsize_ContextConfigurationDomDocumentMapping)
	_ = this
	ContextConfigurationDomDocumentMapping__init_1(this, p_contextConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ContextConfigurationDomDocumentMapping__m_toXmlDoc_0(this int64) int64 {
	var l_document int64 = DomDocumentHelper__s_create_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_toXmlNode_1__hO(ContextConfigurationView__new_1(ContextConfigurationDomDocumentMapping__uget_contextConfigurationInterface(this)), l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_document, l_node)
	if (jexc != 0) {
		return 0
	}
	return l_document
	return 0
	return 0
}
func ContextConfigurationDomDocumentMapping__m_toDomDocumentString_0(this int64) int64 {
	return XmlDocumentHelper__s_toString_1__hO(jm_toXmlDoc_0(this))
	return 0
	return 0
}

