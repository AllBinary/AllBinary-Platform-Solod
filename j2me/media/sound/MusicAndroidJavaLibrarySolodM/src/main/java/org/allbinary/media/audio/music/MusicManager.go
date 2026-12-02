// Generated Code Do Not Modify
// jpackage org.allbinary.media.audio.music
// jclass MusicManager extends Object
// jfield MusicManager PLAY FOR commonStrings musicStrings commonStateStrings basicArrayListUtil resourceUtil androidServicesUtil gameTickTimeDelayHelper timeDelayHelper timeDelayHelper2 songList currentSongSound nextSongSound leftVolume rightVolume musicServiceClass currentIntent
var MusicManager__sinit int64 = 0
func MusicManager__clinit() int64 {
	if (MusicManager__sinit != 0) {
		return 0
	}
	MusicManager__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MusicManager__initFields(this int64) int64 {
	MusicManager__uset_PLAY(this, jr_literal(&jls_034588ed1b88, "Play "))
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_FOR(this, jr_literal(&jls_9b5a56ffc809, " for: "))
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_musicStrings(this, MusicStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_commonStateStrings(this, CommonStateStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_resourceUtil(this, ResourceUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_androidServicesUtil(this, AndroidServicesUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_gameTickTimeDelayHelper(this, GameTickTimeDelayHelperFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_timeDelayHelper(this, TimeDelayHelper__new_1(0))
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_timeDelayHelper2(this, TimeDelayHelper__new_1(1200))
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_currentSongSound(this, NoSound__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_nextSongSound(this, NoSound__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_leftVolume(this, 100)
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_rightVolume(this, 100)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MusicManager__init_2(this int64, p_musicServiceClass int64, p_songList int64) int64 {
	var l_musicServiceClass int64 = p_musicServiceClass
	_ = l_musicServiceClass
	var l_songList int64 = p_songList
	_ = l_songList
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MusicManager__initFields(this)
	PreLogUtil__s_put_3__hSOS(jr_concat(jgetf_CONTEXT(MusicManager__uget_commonStateStrings(this)), jr_strOf(jm_getContext_0(MusicManager__uget_resourceUtil(this)))), this, jgetf_CONSTRUCTOR(MusicManager__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_musicServiceClass(this, l_musicServiceClass)
	MusicManager__uset_currentIntent(this, Intent__new_2(jm_getContext_0(MusicManager__uget_resourceUtil(this)), l_musicServiceClass))
	if (jexc != 0) {
		return 0
	}
	MusicManager__uset_songList(this, l_songList)
	return 0
	return 0
}
func MusicManager__new_2(p_musicServiceClass int64, p_songList int64) int64 {
	MusicManager__clinit()
	var this int64 = jnew(jcid_MusicManager, jsize_MusicManager)
	_ = this
	MusicManager__init_2(this, p_musicServiceClass, p_songList)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MusicManager__m_nextSong_3__pOII(this int64, p_nextSongSound int64, p_leftVolume int64, p_rightVolume int64) int64 {
	var l_nextSongSound int64 = p_nextSongSound
	_ = l_nextSongSound
	var l_leftVolume int64 = p_leftVolume
	_ = l_leftVolume
	var l_rightVolume int64 = p_rightVolume
	_ = l_rightVolume
	if jt(jb((l_nextSongSound == 0))) {
		l_nextSongSound = NoSound__s_getInstance_0()
		if (jexc != 0) {
			return 0
		}
	}
	MusicManager__uset_nextSongSound(this, l_nextSongSound)
	MusicManager__uset_leftVolume(this, l_leftVolume)
	MusicManager__uset_rightVolume(this, l_rightVolume)
	jm_reset_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MusicManager__m_reset_0(this int64) int64 {
	jsetf_delay(MusicManager__uget_timeDelayHelper(this), 0)
	return 0
	return 0
}
func MusicManager__m_process_0(this int64) int64 {
	if jt(jb((jm_size_0(MusicManager__uget_songList(this)) == 0))) {
		return 0
	}
	if jt(jm_isTime_1__hL(MusicManager__uget_timeDelayHelper(this), jgetf_startTime(MusicManager__uget_gameTickTimeDelayHelper(this)))) {
		jm_startNewSong_0(this)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if jt(jm_isTime_1__hL(MusicManager__uget_timeDelayHelper2(this), jgetf_startTime(MusicManager__uget_gameTickTimeDelayHelper(this)))) {
		if jt(jm_isServiceRunning_1__hS(MusicManager__uget_androidServicesUtil(this), jm_getName_0(MusicManager__uget_musicServiceClass(this)))) {
		} else {
			jm_startNewSong_0(this)
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func MusicManager__m_show_0(this int64) int64 {
	{
		var l_index int64 = jm_size_0(MusicManager__uget_songList(this))
		_ = l_index
		var jfirst_N71307 bool = true
		_ = jfirst_N71307
		for {
			jfirst_N71307 = false
			if (!jt(jb((jr_predec(&l_index) >= 0)))) {
				break
			}
			var l_sound int64 = jm_get_1__hI(MusicManager__uget_songList(this), l_index)
			_ = l_sound
			if (jexc != 0) {
				break
			}
			var l_duration int64 = jm_getDuration_0(l_sound)
			_ = l_duration
			if (jexc != 0) {
				break
			}
			PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), MusicManager__uget_PLAY(this)), jm_getResource_0(l_sound)), MusicManager__uget_FOR(this)), l_duration)), this, jgetf_PROCESS(MusicManager__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MusicManager__m_startNewSong_0(this int64) int64 {
	for {
		jm_stopService_1__hO(jm_getContext_0(MusicManager__uget_resourceUtil(this)), MusicManager__uget_currentIntent(this))
		if (jexc != 0) {
			break
		}
		if jt(jb((MusicManager__uget_nextSongSound(this) == NoSound__s_getInstance_0()))) {
			MusicManager__uset_currentSongSound(this, jm_getRandom_1__hO(MusicManager__uget_basicArrayListUtil(this), MusicManager__uget_songList(this)))
			if (jexc != 0) {
				break
			}
		} else {
			MusicManager__uset_currentSongSound(this, MusicManager__uget_nextSongSound(this))
			MusicManager__uset_nextSongSound(this, NoSound__s_getInstance_0())
			if (jexc != 0) {
				break
			}
		}
		var l_duration int64 = jm_getDuration_0(MusicManager__uget_currentSongSound(this))
		_ = l_duration
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), MusicManager__uget_PLAY(this)), jm_getResource_0(MusicManager__uget_currentSongSound(this))), MusicManager__uget_FOR(this)), l_duration)), this, jgetf_PROCESS(MusicManager__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jsetf_delay(MusicManager__uget_timeDelayHelper(this), ji(l_duration))
		jm_putExtra_2__hSI(MusicManager__uget_currentIntent(this), jgetf_SONG_EXTRA(MusicManager__uget_musicStrings(this)), jm_intValue_0(jm_getResourceId_1__hS(MusicManager__uget_resourceUtil(this), jm_getResource_0(MusicManager__uget_currentSongSound(this)))))
		if (jexc != 0) {
			break
		}
		jm_putExtra_2__hSI(MusicManager__uget_currentIntent(this), jgetf_LEFT_VOLUME(MusicManager__uget_musicStrings(this)), MusicManager__uget_leftVolume(this))
		if (jexc != 0) {
			break
		}
		jm_putExtra_2__hSI(MusicManager__uget_currentIntent(this), jgetf_RIGHT_VOLUME(MusicManager__uget_musicStrings(this)), MusicManager__uget_rightVolume(this))
		if (jexc != 0) {
			break
		}
		jm_startService_1__hO(jm_getContext_0(MusicManager__uget_resourceUtil(this)), MusicManager__uget_currentIntent(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_resource int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		_ = l_resource
		if (jexc != 0) {
			return 0
		}
		if jt(jb((MusicManager__uget_currentSongSound(this) != 0))) {
			l_resource = jm_getResource_0(MusicManager__uget_currentSongSound(this))
			if (jexc != 0) {
				return 0
			}
		}
		PreLogUtil__s_putOE_4__hSOSU(jr_concat(jgetf_EXCEPTION_LABEL(MusicManager__uget_commonStrings(this)), l_resource), this, jgetf_PROCESS(MusicManager__uget_commonStrings(this)), l_e)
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
func MusicManager__m_stop_0(this int64) int64 {
	jm_stopService_1__hO(jm_getContext_0(MusicManager__uget_resourceUtil(this)), MusicManager__uget_currentIntent(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MusicManager__s_pause_2__pOO(p_activity int64, p_musicServiceClass int64) int64 {
	MusicManager__clinit()
	var l_activity int64 = p_activity
	_ = l_activity
	var l_musicServiceClass int64 = p_musicServiceClass
	_ = l_musicServiceClass
	var l_commonStateStrings int64 = CommonStateStrings__s_getInstance_0()
	_ = l_commonStateStrings
	if (jexc != 0) {
		return 0
	}
	var l_musicPauseIntent int64 = Intent__new_2(l_activity, l_musicServiceClass)
	_ = l_musicPauseIntent
	if (jexc != 0) {
		return 0
	}
	jm_putExtra_2__hSI(l_musicPauseIntent, jgetf_ON_START_COMMAND(l_commonStateStrings), 1)
	if (jexc != 0) {
		return 0
	}
	jm_startService_1__hO(l_activity, l_musicPauseIntent)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MusicManager__s_resume_2__pOO(p_activity int64, p_musicServiceClass int64) int64 {
	MusicManager__clinit()
	var l_activity int64 = p_activity
	_ = l_activity
	var l_musicServiceClass int64 = p_musicServiceClass
	_ = l_musicServiceClass
	if jt(jm_isServiceRunning_1__hS(AndroidServicesUtil__s_getInstance_0(), jm_getName_0(l_musicServiceClass))) {
		var l_commonStateStrings int64 = CommonStateStrings__s_getInstance_0()
		_ = l_commonStateStrings
		if (jexc != 0) {
			return 0
		}
		var l_musicResumeIntent int64 = Intent__new_2(l_activity, l_musicServiceClass)
		_ = l_musicResumeIntent
		if (jexc != 0) {
			return 0
		}
		jm_putExtra_2__hSI(l_musicResumeIntent, jgetf_ON_START_COMMAND(l_commonStateStrings), 2)
		if (jexc != 0) {
			return 0
		}
		jm_startService_1__hO(l_activity, l_musicResumeIntent)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_034588ed1b88 int64 = 0
var jls_9b5a56ffc809 int64 = 0

