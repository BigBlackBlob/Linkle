import dayjs from 'dayjs';

export const formatDuration = (ms: number | null | undefined) => {
    if (!ms || ms < 0) return "00:00";
    return dayjs(ms).format('mm:ss');
};

export const formatShortDuration = (ms: number | null | undefined) => {
    if (!ms || ms < 0 || !Number.isFinite(ms)) return '0:00';
    const totalSeconds = Math.floor(ms / 1000);
    const minutes = Math.floor(totalSeconds / 60);
    const seconds = totalSeconds % 60;
    return `${minutes}:${String(seconds).padStart(2, '0')}`;
};

export const formatTimeNow = () => {
    return dayjs().format('HH:mm:ss');
};
