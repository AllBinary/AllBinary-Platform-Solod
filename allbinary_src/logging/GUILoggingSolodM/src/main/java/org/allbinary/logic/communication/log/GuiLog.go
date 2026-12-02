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
// jpackage org.allbinary.logic.communication.log
// jclass GuiLog extends Object
// jfield GuiLog logFormatUtil commonStrings
var GuiLog__sinit int64 = 0
var GuiLog__sv_instance int64 = 0
func GuiLog__sget_instance() int64 {
	GuiLog__clinit()
	return GuiLog__sv_instance
	return 0
}
func GuiLog__sset_instance(v int64) int64 {
	GuiLog__clinit()
	GuiLog__sv_instance = v
	return v
	return 0
}
func GuiLog__clinit() int64 {
	if (GuiLog__sinit != 0) {
		return 0
	}
	GuiLog__sinit = 1
	Object__clinit()
	GuiLog__sv_instance = GuiLog__new_0()
	return 0
	return 0
}
func GuiLog__initFields(this int64) int64 {
	GuiLog__uset_logFormatUtil(this, LogFormatUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GuiLog__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GuiLog__s_getInstance_0() int64 {
	GuiLog__clinit()
	return GuiLog__sget_instance()
	return 0
	return 0
}
func GuiLog__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GuiLog__initFields(this)
	return 0
	return 0
}
func GuiLog__new_0() int64 {
	GuiLog__clinit()
	var this int64 = jnew(jcid_GuiLog, jsize_GuiLog)
	_ = this
	GuiLog__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GuiLog__m_showDialog_1__pS(this int64, p_msg int64) int64 {
	var l_msg int64 = p_msg
	_ = l_msg
	var l_error int64 = JDialog__new_0()
	_ = l_error
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = ji((jm_length_0(l_msg) * 9))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_x int64 = l_size
	_ = l_x
	if jt(jb((l_x > 550))) {
		l_x = 550
	}
	jm_setLayout_1__hO(jm_getContentPane_0(l_error), GridLayout__new_2(1, 1))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_size > 255))) {
		var l_y int64 = 550
		_ = l_y
		jm_setSize_2__hII(l_error, l_x, l_y)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(jm_getContentPane_0(l_error), JScrollPane__new_1(JTextArea__new_1(l_msg)))
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((l_size > 0))) {
		var l_y int64 = 50
		_ = l_y
		jm_setSize_2__hII(l_error, l_x, l_y)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(jm_getContentPane_0(l_error), JScrollPane__new_1(JLabel__new_1(l_msg)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_show_0(l_error)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GuiLog__m_put_3__pSOS(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	return jm_put_4__hSOSN(this, l_specialMessage, l_anyType, l_functionName, 0)
	return 0
	return 0
}
func GuiLog__m_put_4__pSOSO(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	for {
		var l_data int64 = jm_get_4__hSSSO(GuiLog__uget_logFormatUtil(this), l_specialMessage, jr_classNameOf(l_anyType), l_functionName, l_exception)
		_ = l_data
		if (jexc != 0) {
			break
		}
		jm_showDialog_1__hS(this, l_data)
		if (jexc != 0) {
			break
		}
		jr_println(l_data)
		if (jexc != 0) {
			break
		}
		return l_data
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(GuiLog__uget_commonStrings(this)), this, jr_literal(&jls_27cdaa991221, "put"), l_e)
		if (jexc != 0) {
			return 0
		}
		return jr_literal(&jls_83a4dd15679b, "Logging Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GuiLog__m_put_3__pSSS(this int64, p_specialMessage int64, p_className int64, p_functionName int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	return jm_put_4__hSSSN(this, l_specialMessage, l_className, l_functionName, 0)
	return 0
	return 0
}
func GuiLog__m_put_4__pSSSO(this int64, p_specialMessage int64, p_className int64, p_functionName int64, p_exception int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	for {
		var l_data int64 = jm_get_4__hSSSO(GuiLog__uget_logFormatUtil(this), l_specialMessage, l_className, l_functionName, l_exception)
		_ = l_data
		if (jexc != 0) {
			break
		}
		jm_showDialog_1__hS(this, l_data)
		if (jexc != 0) {
			break
		}
		jr_println(l_data)
		if (jexc != 0) {
			break
		}
		return l_data
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(GuiLog__uget_commonStrings(this)), this, jr_literal(&jls_27cdaa991221, "put"), l_e)
		if (jexc != 0) {
			return 0
		}
		return jr_literal(&jls_83a4dd15679b, "Logging Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_27cdaa991221 int64 = 0
var jls_83a4dd15679b int64 = 0

