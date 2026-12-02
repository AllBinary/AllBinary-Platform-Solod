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
// jpackage org.allbinary.data.tree.dom.document
// jclass DomDocumentFileHelper extends Object
var DomDocumentFileHelper__sinit int64 = 0
func DomDocumentFileHelper__clinit() int64 {
	if (DomDocumentFileHelper__sinit != 0) {
		return 0
	}
	DomDocumentFileHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DomDocumentFileHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func DomDocumentFileHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DomDocumentFileHelper__initFields(this)
	return 0
	return 0
}
func DomDocumentFileHelper__new_0() int64 {
	DomDocumentFileHelper__clinit()
	var this int64 = jnew(jcid_DomDocumentFileHelper, jsize_DomDocumentFileHelper)
	_ = this
	DomDocumentFileHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DomDocumentFileHelper__s_createDocument_1__pO(p_xmlFile int64) int64 {
	DomDocumentFileHelper__clinit()
	var l_xmlFile int64 = p_xmlFile
	_ = l_xmlFile
	for {
		return DomDocumentHelper__s_create_1__hU(AbFileInputStream__s_createFromAbFile_1__hO(l_xmlFile))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func DomDocumentFileHelper__s_save_2__pOO(p_file int64, p_document int64) int64 {
	DomDocumentFileHelper__clinit()
	var l_file int64 = p_file
	_ = l_file
	var l_document int64 = p_document
	_ = l_document
	var l_dataOutputStream int64 = 0
	_ = l_dataOutputStream
	for {
		var l_copyTransformerFactory int64 = TransformerFactory__s_newInstance_0()
		_ = l_copyTransformerFactory
		if (jexc != 0) {
			break
		}
		var l_copyTransformer int64 = jm_newTransformer_0(l_copyTransformerFactory)
		_ = l_copyTransformer
		if (jexc != 0) {
			break
		}
		var l_domSource int64 = DOMSource__new_1(l_document)
		_ = l_domSource
		if (jexc != 0) {
			break
		}
		if jt(jm_isFile_0(l_file)) {
			jm_delete_0(l_file)
			if (jexc != 0) {
				break
			}
		}
		jm_createNewFile_0(l_file)
		if (jexc != 0) {
			break
		}
		l_dataOutputStream = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_file)
		if (jexc != 0) {
			break
		}
		var l_streamResult int64 = StreamResult__new_1(l_dataOutputStream)
		_ = l_streamResult
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(l_copyTransformer, l_domSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	{
		var jsave_N70172 int64 = jexc
		_ = jsave_N70172
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N70172
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

