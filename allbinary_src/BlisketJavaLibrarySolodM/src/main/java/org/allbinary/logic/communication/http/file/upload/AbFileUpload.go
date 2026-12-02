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
// jpackage org.allbinary.logic.communication.http.file.upload
// jclass AbFileUpload extends FileUpload
var AbFileUpload__sinit int64 = 0
func AbFileUpload__clinit() int64 {
	if (AbFileUpload__sinit != 0) {
		return 0
	}
	AbFileUpload__sinit = 1
	FileUpload__clinit()
	return 0
	return 0
}
func AbFileUpload__initFields(this int64) int64 {
	return 0
	return 0
}
func AbFileUpload__init_1(this int64, p_fileItemFactory int64) int64 {
	var l_fileItemFactory int64 = p_fileItemFactory
	_ = l_fileItemFactory
	FileUpload__init_1(this, l_fileItemFactory)
	if (jexc != 0) {
		return 0
	}
	AbFileUpload__initFields(this)
	return 0
	return 0
}
func AbFileUpload__new_1(p_fileItemFactory int64) int64 {
	AbFileUpload__clinit()
	var this int64 = jnew(jcid_AbFileUpload, jsize_AbFileUpload)
	_ = this
	AbFileUpload__init_1(this, p_fileItemFactory)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbFileUpload__m_getItemIterator_1__pO(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	return FileUpload__m_getItemIterator_1__hO(this, ServletRequestContext__new_1(l_request))
	return 0
	return 0
}

