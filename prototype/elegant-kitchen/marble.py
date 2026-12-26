"""python3 marble.py calacatta|nero|verde : writes stone/<name>.webp, a seamless tile. numpy only."""
import sys, numpy as np
from PIL import Image
N = 1400
def field(rng, beta, lo=0, hi=1e9, aniso=(1, 1, 0)):
    """Periodic noise with a power-law spectrum, stretched along an angle; unit variance."""
    fy = np.fft.fftfreq(N)[:, None] * N; fx = np.fft.rfftfreq(N)[None, :] * N
    a = np.deg2rad(aniso[2]); u = (fx*np.cos(a) + fy*np.sin(a)) * aniso[0]; v = (-fx*np.sin(a) + fy*np.cos(a)) * aniso[1]
    k = np.hypot(u, v); k[0, 0] = 1
    amp = k ** (-beta/2) * (k >= lo) * (k <= hi); amp[0, 0] = 0
    f = np.fft.irfft2(amp * np.exp(2j*np.pi*rng.random(k.shape)), (N, N)); return (f - f.mean()) / f.std()
def warp(f, dx, dy):
    y, x = np.mgrid[0:N, 0:N].astype(float); x = (x+dx) % N; y = (y+dy) % N
    x0, y0 = x.astype(int) % N, y.astype(int) % N; fx, fy = x-np.floor(x), y-np.floor(y); x1, y1 = (x0+1) % N, (y0+1) % N
    return (f[y0,x0]*(1-fx)+f[y0,x1]*fx)*(1-fy)+(f[y1,x0]*(1-fx)+f[y1,x1]*fx)*fy
def vein(rng, ang, stretch, beta, hi, width, bend, fade):
    """Lines where a warped field crosses zero: width in px, breaking up where fade noise is low."""
    f = field(rng, beta + 0.7, 0, hi, (stretch, 1, ang)); f = warp(f, bend*field(rng, 4.4, 0, 60), bend*field(rng, 4.4, 0, 60))
    gy, gx = np.gradient(f); d = np.abs(f) / (np.hypot(gx, gy) + 2e-4)          # distance to the line in px
    w = width * np.exp(0.55*field(rng, 3, 0, 24)); m = np.clip(0.5 + fade[1]*(field(rng, 3, 0, 9) - fade[0]), 0, 1)
    return np.exp(-(d/w)**1.3) * m
mix = lambda c, t, a: c + (np.array(t)/255 - c) * np.clip(a, 0, 1)[..., None]
def calacatta(r):
    c = np.ones((N, N, 3)) * np.array([250, 250, 249]) / 255
    c = mix(c, [226, 228, 230], 0.26*np.clip(0.3+0.5*field(r, 3.4, 0, 40, (2.6, 1, 38)), 0, 1))
    broad = vein(r, 38, 3.2, 3.6, 14, 26, 60, (0.1, 0.8)); c = mix(c, [196, 200, 203], 0.34*broad)
    c = mix(c, [158, 160, 160], 0.62*vein(r, 38, 3.2, 3.6, 14, 3.2, 60, (0.25, 0.9)))
    c = mix(c, [196, 176, 136], 0.34*vein(r, 32, 5, 3.6, 16, 4, 60, (0.8, 0.9)))
    return mix(c, [176, 179, 181], 0.42*vein(r, 50, 4.5, 3.2, 22, 1.3, 46, (0.5, 0.9)))
def nero(r):
    c = np.ones((N, N, 3)) * np.array([17, 18, 18]) / 255
    c = mix(c, [38, 41, 40], 0.5*np.clip(0.2+0.45*field(r, 3.0, 0, 90), 0, 1))
    c = mix(c, [96, 98, 95], 0.22*vein(r, -34, 3, 3.6, 12, 16, 60, (0.5, 0.9)))
    c = mix(c, [226, 224, 216], 0.8*vein(r, -34, 3, 3.6, 12, 1.7, 60, (0.35, 1.0)))
    c = mix(c, [201, 170, 104], 0.5*vein(r, -40, 5, 3.6, 14, 1.4, 60, (0.9, 1.0)))
    return mix(c, [178, 178, 172], 0.45*vein(r, -52, 4.5, 3.2, 20, 0.8, 44, (0.7, 0.9)))
def verde(r):
    c = np.ones((N, N, 3)) * np.array([15, 48, 36]) / 255
    c = mix(c, [7, 27, 21], 0.85*np.clip(0.3+0.55*field(r, 2.7, 0, 200), 0, 1)); c = mix(c, [34, 86, 64], 0.55*np.clip(-0.35+0.5*field(r, 2.6, 0, 200), 0, 1))
    c = mix(c, [92, 146, 118], 0.34*vein(r, 24, 4.5, 3.6, 16, 5, 60, (0.35, 0.9)))
    c = mix(c, [190, 217, 197], 0.5*vein(r, 24, 4.5, 3.6, 16, 1.2, 60, (0.25, 1.0)))
    return mix(c, [128, 178, 150], 0.36*vein(r, 58, 4.5, 3.2, 20, 0.8, 40, (0.4, 0.9)))
name = sys.argv[1]; seed = int(sys.argv[2]) if len(sys.argv) > 2 else 7
r = np.random.default_rng(seed); c = globals()[name](r) + r.normal(0, 0.0035, (N, N, 1))
out = f'stone/{name}{"" if len(sys.argv) < 3 else "-" + sys.argv[2]}'
im = Image.fromarray((np.clip(c, 0, 1)*255).astype('uint8')); im.save(out + '.webp', quality=72, method=6); im.resize((500, 500), Image.LANCZOS).save(out + '.png')
