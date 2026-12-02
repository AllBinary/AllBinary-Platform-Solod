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
// jpackage org.allbinary.input.automation.module.generic
// jclass GenericConfigData extends Object
var GenericConfigData__sinit int64 = 0
var GenericConfigData__sv_RELATIVE_PATH int64 = 0
func GenericConfigData__sget_RELATIVE_PATH() int64 {
	GenericConfigData__clinit()
	return GenericConfigData__sv_RELATIVE_PATH
	return 0
}
func GenericConfigData__sset_RELATIVE_PATH(v int64) int64 {
	GenericConfigData__clinit()
	GenericConfigData__sv_RELATIVE_PATH = v
	return v
	return 0
}
var GenericConfigData__sv_CONFIG_PATH int64 = 0
func GenericConfigData__sget_CONFIG_PATH() int64 {
	GenericConfigData__clinit()
	return GenericConfigData__sv_CONFIG_PATH
	return 0
}
func GenericConfigData__sset_CONFIG_PATH(v int64) int64 {
	GenericConfigData__clinit()
	GenericConfigData__sv_CONFIG_PATH = v
	return v
	return 0
}
var GenericConfigData__sv_MODULE_RELATIVE_PATH int64 = 0
func GenericConfigData__sget_MODULE_RELATIVE_PATH() int64 {
	GenericConfigData__clinit()
	return GenericConfigData__sv_MODULE_RELATIVE_PATH
	return 0
}
func GenericConfigData__sset_MODULE_RELATIVE_PATH(v int64) int64 {
	GenericConfigData__clinit()
	GenericConfigData__sv_MODULE_RELATIVE_PATH = v
	return v
	return 0
}
var GenericConfigData__sv_GAME_MODULE_RELATIVE_PATH int64 = 0
func GenericConfigData__sget_GAME_MODULE_RELATIVE_PATH() int64 {
	GenericConfigData__clinit()
	return GenericConfigData__sv_GAME_MODULE_RELATIVE_PATH
	return 0
}
func GenericConfigData__sset_GAME_MODULE_RELATIVE_PATH(v int64) int64 {
	GenericConfigData__clinit()
	GenericConfigData__sv_GAME_MODULE_RELATIVE_PATH = v
	return v
	return 0
}
var GenericConfigData__sv_MMO_GAME_MODULE_RELATIVE_PATH int64 = 0
func GenericConfigData__sget_MMO_GAME_MODULE_RELATIVE_PATH() int64 {
	GenericConfigData__clinit()
	return GenericConfigData__sv_MMO_GAME_MODULE_RELATIVE_PATH
	return 0
}
func GenericConfigData__sset_MMO_GAME_MODULE_RELATIVE_PATH(v int64) int64 {
	GenericConfigData__clinit()
	GenericConfigData__sv_MMO_GAME_MODULE_RELATIVE_PATH = v
	return v
	return 0
}
var GenericConfigData__sv_FREE_MMO_GAME_MODULE_RELATIVE_PATH int64 = 0
func GenericConfigData__sget_FREE_MMO_GAME_MODULE_RELATIVE_PATH() int64 {
	GenericConfigData__clinit()
	return GenericConfigData__sv_FREE_MMO_GAME_MODULE_RELATIVE_PATH
	return 0
}
func GenericConfigData__sset_FREE_MMO_GAME_MODULE_RELATIVE_PATH(v int64) int64 {
	GenericConfigData__clinit()
	GenericConfigData__sv_FREE_MMO_GAME_MODULE_RELATIVE_PATH = v
	return v
	return 0
}
func GenericConfigData__clinit() int64 {
	if (GenericConfigData__sinit != 0) {
		return 0
	}
	GenericConfigData__sinit = 1
	Object__clinit()
	GenericConfigData__sv_RELATIVE_PATH = jr_literal(&jls_35b69e97519e, "./")
	GenericConfigData__sv_CONFIG_PATH = jr_literal(&jls_fc248466bc0b, "modules/configs/")
	GenericConfigData__sv_MODULE_RELATIVE_PATH = jr_concat(jr_concat(GenericConfigData__sget_RELATIVE_PATH(), GenericConfigData__sget_CONFIG_PATH()), jr_literal(&jls_032594ba69b3, "allbinary/input/automation/module/"))
	GenericConfigData__sv_GAME_MODULE_RELATIVE_PATH = jr_concat(GenericConfigData__sget_MODULE_RELATIVE_PATH(), jr_literal(&jls_1423247bc1fe, "game/"))
	GenericConfigData__sv_MMO_GAME_MODULE_RELATIVE_PATH = jr_concat(GenericConfigData__sget_GAME_MODULE_RELATIVE_PATH(), jr_literal(&jls_c206d7d8019d, "mmog/"))
	GenericConfigData__sv_FREE_MMO_GAME_MODULE_RELATIVE_PATH = jr_literal(&jls_4ea0f422bffa, "free/")
	return 0
	return 0
}
func GenericConfigData__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericConfigData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericConfigData__initFields(this)
	return 0
	return 0
}
func GenericConfigData__new_0() int64 {
	GenericConfigData__clinit()
	var this int64 = jnew(jcid_GenericConfigData, jsize_GenericConfigData)
	_ = this
	GenericConfigData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_35b69e97519e int64 = 0
var jls_fc248466bc0b int64 = 0
var jls_032594ba69b3 int64 = 0
var jls_1423247bc1fe int64 = 0
var jls_c206d7d8019d int64 = 0
var jls_4ea0f422bffa int64 = 0

