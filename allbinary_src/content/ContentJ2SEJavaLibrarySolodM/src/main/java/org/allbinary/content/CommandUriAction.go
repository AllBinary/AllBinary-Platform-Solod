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
// jpackage org.allbinary.content
// jclass CommandUriAction extends Object
// jfield CommandUriAction logUtil commonStrings hashtable
var CommandUriAction__sinit int64 = 0
var CommandUriAction__sv_instance int64 = 0
func CommandUriAction__sget_instance() int64 {
	CommandUriAction__clinit()
	return CommandUriAction__sv_instance
	return 0
}
func CommandUriAction__sset_instance(v int64) int64 {
	CommandUriAction__clinit()
	CommandUriAction__sv_instance = v
	return v
	return 0
}
func CommandUriAction__clinit() int64 {
	if (CommandUriAction__sinit != 0) {
		return 0
	}
	CommandUriAction__sinit = 1
	Object__clinit()
	CommandUriAction__sv_instance = CommandUriAction__new_0()
	return 0
	return 0
}
func CommandUriAction__initFields(this int64) int64 {
	CommandUriAction__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CommandUriAction__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CommandUriAction__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CommandUriAction__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return CommandUriAction__initFields(this)
	return 0
}
func CommandUriAction__new_0() int64 {
	CommandUriAction__clinit()
	var this int64 = jnew(jcid_CommandUriAction, jsize_CommandUriAction)
	_ = this
	CommandUriAction__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CommandUriAction__s_getInstance_0() int64 {
	CommandUriAction__clinit()
	return CommandUriAction__sget_instance()
	return 0
	return 0
}
func CommandUriAction__m_add_2__pOS(this int64, p_command int64, p_url int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	var l_url int64 = p_url
	_ = l_url
	jm_put_2__hOS(CommandUriAction__uget_hashtable(this), l_command, l_url)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CommandUriAction__m_process_1__pO(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	for {
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(CommandUriAction__uget_logUtil(this), jgetf_EXCEPTION(CommandUriAction__uget_commonStrings(this)), this, jgetf_PROCESS(CommandUriAction__uget_commonStrings(this)), l_e)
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
func CommandUriAction__m_getIntent_1__pO(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	var l_url int64 = jm_get_1__hO(CommandUriAction__uget_hashtable(this), l_command)
	_ = l_url
	if (jexc != 0) {
		return 0
	}
	return CommandUriAction__uget_intent(this)
	return 0
	return 0
}

