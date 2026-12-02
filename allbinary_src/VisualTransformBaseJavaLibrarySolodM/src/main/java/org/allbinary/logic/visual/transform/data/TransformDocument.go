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
// jpackage org.allbinary.logic.visual.transform.data
// jclass TransformDocument extends Object implements TransformDocumentInterface
// jfield TransformDocument logUtil commonStrings baseNode document
var TransformDocument__sinit int64 = 0
func TransformDocument__clinit() int64 {
	if (TransformDocument__sinit != 0) {
		return 0
	}
	TransformDocument__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformDocument__initFields(this int64) int64 {
	TransformDocument__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformDocument__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformDocument__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformDocument__initFields(this)
	for {
		TransformDocument__uset_document(this, DomDocumentHelper__s_create_0())
		if (jexc != 0) {
			break
		}
		var l_allbinaryNode int64 = jm_createElement_1__hS(TransformDocument__uget_document(this), jr_literal(&jls_b98efc1e7ae1, "allbinary"))
		_ = l_allbinaryNode
		if (jexc != 0) {
			break
		}
		TransformDocument__uset_baseNode(this, l_allbinaryNode)
		jm_appendChild_1__hO(TransformDocument__uget_document(this), TransformDocument__uget_baseNode(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hOOS(TransformDocument__uget_logUtil(this), jm_log_0(this), this, jgetf_CONSTRUCTOR(TransformDocument__uget_commonStrings(this)))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformDocument__uget_logUtil(this), jgetf_EXCEPTION(TransformDocument__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TransformDocument__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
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
func TransformDocument__new_0() int64 {
	TransformDocument__clinit()
	var this int64 = jnew(jcid_TransformDocument, jsize_TransformDocument)
	_ = this
	TransformDocument__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformDocument__m_getBaseNode_0(this int64) int64 {
	return TransformDocument__uget_baseNode(this)
	return 0
	return 0
}
func TransformDocument__m_getDoc_0(this int64) int64 {
	return TransformDocument__uget_document(this)
	return 0
	return 0
}
func TransformDocument__m_log_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jb((TransformDocument__uget_baseNode(this) != 0))) {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3aae0895971d, "BaseNode: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hU(l_stringBuffer, jm_getNodeName_0(TransformDocument__uget_baseNode(this)))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dec8059f7036, "Log-Error: BaseNode is Null"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f275ae60b314, "\x0aDocument: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, XmlDocumentHelper__s_toString_1__hO(TransformDocument__uget_document(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_b98efc1e7ae1 int64 = 0
var jls_3aae0895971d int64 = 0
var jls_dec8059f7036 int64 = 0
var jls_f275ae60b314 int64 = 0

