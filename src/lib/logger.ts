import { isEnableDebug } from './settings.ts';

function logDebug(msg: string, obj?: unknown): void {
    if (isEnableDebug()) {
        if (obj) {
            console.debug('[Ledgerly Debug] ' + msg, obj);
        } else {
            console.debug('[Ledgerly Debug] ' + msg);
        }
    }
}

function logInfo(msg: string, obj?: unknown): void {
    if (obj) {
        console.info('[Ledgerly Info] ' + msg, obj);
    } else {
        console.info('[Ledgerly Info] ' + msg);
    }
}

function logWarn(msg: string, obj?: unknown): void {
    if (obj) {
        console.warn('[Ledgerly Warn] ' + msg, obj);
    } else {
        console.warn('[Ledgerly Warn] ' + msg);
    }
}

function logError(msg: string, obj?: unknown): void {
    if (obj) {
        console.error('[Ledgerly Error] ' + msg, obj);
    } else {
        console.error('[Ledgerly Error] ' + msg);
    }
}

export default {
    debug: logDebug,
    info: logInfo,
    warn: logWarn,
    error: logError
};
