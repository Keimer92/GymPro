// Audio utility for system sounds
// Uses Web Audio API to generate sounds without external files

type AudioWindow = Window & { webkitAudioContext?: typeof AudioContext };

let context: AudioContext | null = null;

const audioContext = (): AudioContext => {
    if (!context) {
        const Ctor = (window as AudioWindow).webkitAudioContext ?? AudioContext;
        context = new Ctor();
    }
    return context;
};

export const playSound = (type: "success" | "warning" | "error") => {
    const ctx = audioContext();
    if (ctx.state === "suspended") {
        void ctx.resume();
    }

    const oscillator = ctx.createOscillator();
    const gainNode = ctx.createGain();

    oscillator.connect(gainNode);
    gainNode.connect(ctx.destination);

    const now = ctx.currentTime;

    switch (type) {
        case "success":
            // Pleasant high-pitch "ding"
            oscillator.type = "sine";
            oscillator.frequency.setValueAtTime(500, now);
            oscillator.frequency.exponentialRampToValueAtTime(1000, now + 0.1);
            gainNode.gain.setValueAtTime(0.1, now);
            gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.5);
            oscillator.start(now);
            oscillator.stop(now + 0.5);
            break;

        case "warning":
            // Two quick beeps
            oscillator.type = "triangle";
            oscillator.frequency.setValueAtTime(600, now);
            gainNode.gain.setValueAtTime(0.1, now);
            gainNode.gain.setValueAtTime(0, now + 0.1);
            gainNode.gain.setValueAtTime(0.1, now + 0.15);
            gainNode.gain.setValueAtTime(0, now + 0.25);
            oscillator.start(now);
            oscillator.stop(now + 0.3);
            break;

        case "error":
            // Low-pitch "buzz"
            oscillator.type = "sawtooth";
            oscillator.frequency.setValueAtTime(150, now);
            oscillator.frequency.linearRampToValueAtTime(100, now + 0.3);
            gainNode.gain.setValueAtTime(0.1, now);
            gainNode.gain.linearRampToValueAtTime(0.01, now + 0.3);
            oscillator.start(now);
            oscillator.stop(now + 0.3);
            break;
    }
};
