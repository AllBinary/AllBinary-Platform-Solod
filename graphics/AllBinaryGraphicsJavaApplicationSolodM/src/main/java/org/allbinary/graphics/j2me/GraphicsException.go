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
// jpackage org.allbinary.graphics.j2me
// jclass GraphicsException extends Exception
// jfield GraphicsException logUtil guiLog
var GraphicsException__sinit int64 = 0
func GraphicsException__clinit() int64 {
	if (GraphicsException__sinit != 0) {
		return 0
	}
	GraphicsException__sinit = 1
	Exception__clinit()
	return 0
	return 0
}
func GraphicsException__initFields(this int64) int64 {
	GraphicsException__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GraphicsException__uset_guiLog(this, GuiLog__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GraphicsException__init_3(this int64, p_msg int64, p_obj int64, p_method int64) int64 {
	var l_msg int64 = p_msg
	_ = l_msg
	var l_obj int64 = p_obj
	_ = l_obj
	var l_method int64 = p_method
	_ = l_method
	Exception__init_1(this, l_msg)
	if (jexc != 0) {
		return 0
	}
	GraphicsException__initFields(this)
	for {
		jm_showDialog_1__hS(GraphicsException__uget_guiLog(this), l_msg)
		if (jexc != 0) {
			break
		}
		jm_put_4__hSOSO(GraphicsException__uget_logUtil(this), l_msg, l_obj, l_method, this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GraphicsException__new_3(p_msg int64, p_obj int64, p_method int64) int64 {
	GraphicsException__clinit()
	var this int64 = jnew(jcid_GraphicsException, jsize_GraphicsException)
	_ = this
	GraphicsException__init_3(this, p_msg, p_obj, p_method)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GraphicsException__init_b_3(this int64, p_msg int64, p_className int64, p_method int64) int64 {
	var l_msg int64 = p_msg
	_ = l_msg
	var l_className int64 = p_className
	_ = l_className
	var l_method int64 = p_method
	_ = l_method
	Exception__init_1(this, l_msg)
	if (jexc != 0) {
		return 0
	}
	GraphicsException__initFields(this)
	for {
		jm_showDialog_1__hS(GraphicsException__uget_guiLog(this), l_msg)
		if (jexc != 0) {
			break
		}
		jm_put_4__hSSSO(GraphicsException__uget_logUtil(this), l_msg, l_className, l_method, this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GraphicsException__new_b_3(p_msg int64, p_className int64, p_method int64) int64 {
	GraphicsException__clinit()
	var this int64 = jnew(jcid_GraphicsException, jsize_GraphicsException)
	_ = this
	GraphicsException__init_b_3(this, p_msg, p_className, p_method)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

