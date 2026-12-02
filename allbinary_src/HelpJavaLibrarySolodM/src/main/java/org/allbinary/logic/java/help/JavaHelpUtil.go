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
// jpackage org.allbinary.logic.java.help
// jclass JavaHelpUtil extends Object
// jfield JavaHelpUtil logUtil point dimension contextSensitiveHelpActionEvent commonStrings
var JavaHelpUtil__sinit int64 = 0
var JavaHelpUtil__sv_instance int64 = 0
func JavaHelpUtil__sget_instance() int64 {
	JavaHelpUtil__clinit()
	return JavaHelpUtil__sv_instance
	return 0
}
func JavaHelpUtil__sset_instance(v int64) int64 {
	JavaHelpUtil__clinit()
	JavaHelpUtil__sv_instance = v
	return v
	return 0
}
func JavaHelpUtil__clinit() int64 {
	if (JavaHelpUtil__sinit != 0) {
		return 0
	}
	JavaHelpUtil__sinit = 1
	Object__clinit()
	JavaHelpUtil__sv_instance = JavaHelpUtil__new_0()
	return 0
	return 0
}
func JavaHelpUtil__initFields(this int64) int64 {
	JavaHelpUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	JavaHelpUtil__uset_point(this, Point__new_2(0, 0))
	if (jexc != 0) {
		return 0
	}
	JavaHelpUtil__uset_dimension(this, Dimension__new_2(640, 480))
	if (jexc != 0) {
		return 0
	}
	JavaHelpUtil__uset_contextSensitiveHelpActionEvent(this, ActionEvent__new_3(JLabel__new_0(), ActionEvent__sget_ACTION_FIRST(), 0))
	if (jexc != 0) {
		return 0
	}
	JavaHelpUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func JavaHelpUtil__s_getInstance_0() int64 {
	JavaHelpUtil__clinit()
	return JavaHelpUtil__sget_instance()
	return 0
	return 0
}
func JavaHelpUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	JavaHelpUtil__initFields(this)
	return 0
	return 0
}
func JavaHelpUtil__new_0() int64 {
	JavaHelpUtil__clinit()
	var this int64 = jnew(jcid_JavaHelpUtil, jsize_JavaHelpUtil)
	_ = this
	JavaHelpUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func JavaHelpUtil__m_getHelpSet_1__pS(this int64, p_filePath int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	for {
		var l_helpSetURI int64 = jm_toURI_0(File__new_1(l_filePath))
		_ = l_helpSetURI
		if (jexc != 0) {
			break
		}
		var l_helpSetURL int64 = jm_toURL_0(l_helpSetURI)
		_ = l_helpSetURL
		if (jexc != 0) {
			break
		}
		return jm_getHelpSet_1__hO(this, l_helpSetURL)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(JavaHelpUtil__uget_logUtil(this), jgetf_EXCEPTION(JavaHelpUtil__uget_commonStrings(this)), JavaHelpUtil__s_getInstance_0(), jr_literal(&jls_ab7f497aa8e3, "set"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func JavaHelpUtil__m_getHelpSet_1__pO(this int64, p_url int64) int64 {
	var l_url int64 = p_url
	_ = l_url
	for {
		return HelpSet__new_2(0, l_url)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(JavaHelpUtil__uget_logUtil(this), jgetf_EXCEPTION(JavaHelpUtil__uget_commonStrings(this)), JavaHelpUtil__s_getInstance_0(), jr_literal(&jls_ab7f497aa8e3, "set"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func JavaHelpUtil__m_show_1__pO(this int64, p_helpSet int64) int64 {
	var l_helpSet int64 = p_helpSet
	_ = l_helpSet
	for {
		var l_helpBroker int64 = jm_createHelpBroker_0(l_helpSet)
		_ = l_helpBroker
		if (jexc != 0) {
			break
		}
		jm_setLocation_1__hO(l_helpBroker, JavaHelpUtil__uget_point(this))
		if (jexc != 0) {
			break
		}
		jm_setSize_1__hO(l_helpBroker, JavaHelpUtil__uget_dimension(this))
		if (jexc != 0) {
			break
		}
		jm_actionPerformed_1__hO(DisplayHelpFromSource__new_1(l_helpBroker), JavaHelpUtil__uget_contextSensitiveHelpActionEvent(this))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(JavaHelpUtil__uget_logUtil(this), jr_literal(&jls_0e98397ec6bb, "CSH Action"), JavaHelpUtil__s_getInstance_0(), jr_literal(&jls_0b23a4ded668, "show"))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(JavaHelpUtil__uget_logUtil(this), jgetf_EXCEPTION(JavaHelpUtil__uget_commonStrings(this)), JavaHelpUtil__s_getInstance_0(), jr_literal(&jls_0b23a4ded668, "show"), l_e)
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
func JavaHelpUtil__s_main_1__pA(p_args int64) int64 {
	JavaHelpUtil__clinit()
	var l_args int64 = p_args
	_ = l_args
	for {
		var l_javaHelpUtil int64 = JavaHelpUtil__s_getInstance_0()
		_ = l_javaHelpUtil
		if (jexc != 0) {
			break
		}
		jm_show_1__hO(l_javaHelpUtil, jm_getHelpSet_1__hS(l_javaHelpUtil, jr_literal(&jls_4017fced711a, "G:/mnt/bc/mydev/working/automation/InputAutomationJavaApplication/AllBinaryInputAutomationHelp/AllBinaryInputAutomation.hs")))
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
var jls_ab7f497aa8e3 int64 = 0
var jls_0e98397ec6bb int64 = 0
var jls_0b23a4ded668 int64 = 0
var jls_4017fced711a int64 = 0

