// Pip. Orthographic fur renderer. Coordinates in rig units, Y up, Z toward
// camera.
#include <algorithm>
#include <cmath>
#include <cstdio>
#include <cstdlib>
using namespace std;
using F = double;
constexpr F pi = M_PI;
struct V {
  F x, y, z;
  V operator+(V a) const { return {x + a.x, y + a.y, z + a.z}; }
  V operator-(V a) const { return {x - a.x, y - a.y, z - a.z}; }
  V operator*(F k) const { return {x * k, y * k, z * k}; }
  F dot(V a) const { return x * a.x + y * a.y + z * a.z; }
  V cross(V a) const {
    return {y * a.z - z * a.y, z * a.x - x * a.z, x * a.y - y * a.x};
  }
  V unit() const { return *this * (1 / sqrt(dot(*this) + 1e-10)); }
};
V mix(V a, V b, F t) { return a + (b - a) * t; }
F sat(F t) { return clamp(t, 0., 1.); }
F smooth(F t) {
  t = sat(t);
  return t * t * (3 - 2 * t);
}
F sq(F x) { return x * x; }
unsigned seed;
F r() {
  seed ^= seed << 13;
  seed ^= seed >> 17;
  seed ^= seed << 5;
  return seed * 2.3283064365386963e-10;
}
constexpr int S = 3, W = 320 * S, H = 240 * S;
float depth[H * W];
unsigned char rgba[H * W * 4];
// Rotate the skeleton toward the viewer around the pelvis. The head
// tracks the viewer separately from the shoulders during a direction change.
F turnCos = 1, turnSin = 0;
V swivel(V p) {
  F x = p.x - 163;
  return {163 + x * turnCos - (p.z - 7) * turnSin, p.y,
          p.z * turnCos + x * turnSin};
}
void strand(V p, V d, V c, int width = 1) {
  if (turnSin > 0) {
    V end = swivel(p + d);
    p = swivel(p);
    d = end - p;
  }
  int count = 1 + int(S * max(abs(d.x), abs(d.y)));
  for (int i = 0; i <= count; i++) {
    F t = F(i) / count;
    V v = p + d * t;
    int x = int((v.x * .94 + 7) * S),
        y = int((224 - v.y * .94 - .085 * v.z) * S);
    if (x < 0 || y < 0 || x + width >= W || y + width >= H)
      continue;
    for (int a = 0; a < width; a++)
      for (int b = 0; b < width; b++) {
        int k = (y + a) * W + x + b;
        if (depth[k] > v.z)
          continue;
        depth[k] = v.z;
        V col = c * (.78 + .28 * t);
        rgba[4 * k] = clamp(col.x, 0., 255.);
        rgba[4 * k + 1] = clamp(col.y, 0., 255.);
        rgba[4 * k + 2] = clamp(col.z, 0., 255.);
        rgba[4 * k + 3] = 255;
      }
  }
}
V ash{143, 138, 130}, coal{47, 43, 41}, milk{249, 242, 224}, soot{25, 22, 23};
void hair(V p, V normal, V comb, V col, F length, F rough = .62) {
  F key = normal.dot({-.28, .85, .46});
  F light = .68 + .41 * key + .15 * max(0., 1 - normal.z) +
            .19 * pow(max(0., key), 4);
  V tint = mix({.77, .86, 1}, {1.03, 1, .94}, sat(.65 + key));
  F brightness =
      light * (1 + rough * (r() + r() - .93)) * (.78 + .22 * sat(p.y / 45));
  V c = {col.x * tint.x, col.y * tint.y, col.z * tint.z};
  V fuzz = {r() - .5, r() - .5, r() - .5};
  V dir = (normal * .52 + comb + fuzz * .41).unit();
  strand(p, dir * (length * (.45 + .75 * r())), c * brightness, 2);
}
F yaw, tilt, pitch;
V skull;
V rot(V v) {
  V a = {v.x, v.y * cos(pitch) + v.z * sin(pitch),
         v.z * cos(pitch) - v.y * sin(pitch)};
  V b = {a.x * cos(yaw) + a.z * sin(yaw), a.y, a.z * cos(yaw) - a.x * sin(yaw)};
  return {b.x * cos(tilt) - b.y * sin(tilt), b.y * cos(tilt) + b.x * sin(tilt),
          b.z};
}
V head(V p) { return skull + rot(p); }
template <class Fn> void skin(int n, Fn emit) {
  for (int i = 0; i < n; i++) {
    F y = 2 * r() - 1, a = 2 * pi * r(), w = sqrt(1 - y * y);
    emit(V{w * cos(a), y, w * sin(a)});
  }
}
void face(F blink, F twitch, F chew) {
  // Cheek ruff, central blaze, brows and lateral mask.
  skin(68000, [&](V n) {
    F x = n.x, y = n.y, u = abs(x), z = n.z;
    V p = {40 * x * (1 + .15 * exp(-sq((y + .28) * 3))), 35 * y, 35 * z};
    F mask = abs(y + .03 + .39 * u * u);
    V c = mix(ash, coal, sat(1 - u * 4) * .9);
    if (y < -.35 + .13 * u || mask < .42)
      c = milk;
    if (mask < .205 + .06 * u + .03 * sin(10 * u) && u > .085 + .08 * y &&
        z > -.1)
      c = mix(soot, coal, .28 + .58 * u * u);
    if (y > .26 + .09 * u)
      c = mix(ash, coal, sat(1 - u * 4) * .68);
    if (y < -.69)
      c = milk;
    if (z < 0)
      c = ash;
    hair(head(p), rot(n), rot({x * 1.1, y - .17, -.35}), c, 3 + 6 * u * u, .48);
  });
  for (int side : {-1, 1}) {
    // Cupped ears with pale rims and guard hairs.
    skin(12500, [&](V n) {
      F u = n.x, v = n.y;
      F rad = sqrt(u * u + v * v);
      V p = {side * (29 + v * (6 + twitch)) + 12.5 * u, 30 + 15 * v,
             6 + 6 * n.z - 6 * (1 - rad)};
      V c = rad > .77 ? milk : mix(soot, {126, 87, 77}, sat(.8 - v) * .62);
      if (n.z < 0)
        c = coal;
      hair(head(p), rot(n), rot({u, v, .3}), c, rad > .76 ? 3 : 1.3);
    });
    F open = 1 - .97 * blink;
    V eye = {side * 16., -3, 32};
    skin(4800, [&](V n) {
      V p = eye + V{6.4 * n.x, 6.1 * n.y * open, 4.6 * n.z};
      F rad = hypot(n.x, n.y);
      V c = rad > .46 && rad < .84 ? V{92, 49, 23} * (.8 - .68 * n.y)
                                   : V{12, 10, 12};
      if (n.y > .14)
        c = c + V{49, 61, 71} * n.y;
      if (sq(n.x + .28) + sq(n.y - .37) < .034 ||
          sq(n.x - .45) + sq(n.y + .22) < .007)
        c = milk;
      strand(head(p), {}, c, 2);
    });
  }
  // Tapered nasal bridge and whisker pads.
  skin(19000, [&](V n) {
    V p = {n.x * (17 - 4 * n.z), -15 + 11 * n.y - 5 * n.z, 34 + 19 * n.z};
    V c = mix(milk, ash, sat(n.y) * sat(1 - abs(n.x) * 2));
    if (p.y < -24 - chew && abs(n.x) < .65)
      c = coal;
    hair(head(p), rot(n), rot({n.x, -.2, -.5}), c, 2.6, .32);
  });
  skin(4900, [&](V n) {
    V p = {9 * n.x * (1 + .22 * n.y), -16 + 6 * n.y + chew, 53 + 5 * n.z};
    F l = max(0., n.y * .8 + n.z * .5 - n.x * .25);
    V c = V{15, 13, 16} + V{75, 77, 80} * (pow(l, 5) * (.7 + .3 * r()));
    if (sq(abs(n.x) - .54) + sq(n.y + .15) < .056)
      c = {5, 4, 6};
    strand(head(p), {}, c, 2);
  });
  for (int s : {-1, 1})
    for (int i = 0; i < 8; i++) {
      V a = {s * (9 + r() * 4), -19 + r() * 5, 47};
      V d = {s * (22 + 19 * r()), -13 + r() * 17, 5};
      strand(head(a), rot(d), milk * (.46 + .4 * r()));
    }
}
// Generalised tapered limb with a changing radius along a joint chain.
void limb(V a, V b, F ra, F rb, V coat, F shadow) {
  V axis = (b - a).unit(), right = axis.cross({0, 0, 1}).unit(),
    front = axis.cross(right);
  for (int i = 0; i < 8200; i++) {
    F t = r(), ang = r() * 2 * pi;
    V n = right * cos(ang) + front * sin(ang);
    V p = mix(a, b, t) + n * (ra + (rb - ra) * smooth(t));
    hair(p, n, axis, coat * shadow, 4);
  }
}
void pose(int action, F phase) {
  seed = 5273;
  fill_n(depth, W * H, -1000);
  fill_n(rgba, W * H * 4, 0);
  // End every gesture at the same neutral pose. Wake connects sleep and rest.
  phase = min(1., phase * 30. / 29.);
  F a = 2 * pi * phase, breath = sin(a), pulse = sq(sin(a / 2)),
    wave = sin(2 * a);
  bool run = action == 4, walk = action == 1 || run;
  F sit = action == 5 || action == 11 || action == 12 ? smooth(pulse * 2) : 0;
  F down = action == 2 ? 1 : action == 6 ? 1 - smooth(phase) : 0;
  F stretch = action == 7 ? pulse : 0, pet = action == 3 ? pulse : 0;
  F sniff = action == 9 ? pulse : 0, eat = action == 12 ? sit : 0,
    dig = action == 13 ? pulse : 0;
  F play = action == 14 ? pulse : 0, scratch = action == 11 ? sit : 0;
  F moving = walk ? smooth(min(phase, 1 - phase) * 5) : 0;
  F turn = action == 15 ? smooth(min(phase, 1 - phase) * 2) : 0;
  turnCos = cos(turn * pi / 2);
  turnSin = sin(turn * pi / 2);
  F bob = walk ? (run ? 6 * breath : 2.2 * wave) * moving
               : (action == 10 ? 2.7 : 1.2) * breath;
  V hip = {139 + 18 * stretch, 83 - 41 * sit - 46 * down + bob, 0};
  V chest = {213 - 21 * sit,
             78 + 19 * sit - 46 * down - 48 * stretch - 30 * dig + bob +
                 19 * play,
             14};
  skull = chest + V{34 - 10 * sit - 9 * down,
                    20 + 15 * sit - 14 * down - 9 * stretch - 30 * sniff -
                        17 * dig + pet * 11 + eat * 4 * sin(4 * a),
                    26};
  yaw = .39 + (action == 0 ? .14 * breath : 0) + moving * .60 +
        (action == 8 ? .74 * breath : 0) + .17 * wave * dig - .34 * pet;
  tilt = -.055 + .23 * pet + (action == 10 ? .012 : .06) * breath +
         .26 * scratch + .14 * play * wave;
  pitch = -.12 - .18 * moving - .49 * sniff - .25 * stretch + .28 * pet -
          .42 * dig - .42 * eat - .29 * down;
  // Tail centreline bends from the sacrum with a delayed tip.
  for (int i = 0; i < 51000; i++) {
    F t = r(), k = t * pi, b = r() * 2 * pi;
    F lift =
        (6 + 9 * moving - 4 * down) * (sin(a - 2 * t) + sin(2 * t)) * t * t;
    V p = {hip.x - 17 - (hip.x - 52) * t,
           hip.y - 8 + (40 - hip.y) * sin(k * .53) + t * 6 + lift +
               play * t * 41,
           -9 + 22 * t + down * 48 * t};
    V n = {-.34 * sin(b), sin(b), cos(b)};
    F radius = (12 + 7 * sin(k)) * sqrt(1 - pow(t, 12));
    V coat = sin(11 * pi * t + 1 + .28 * sin(3 * b)) > 0 && t < .92 ? ash * 1.16
                                                                    : coal;
    hair(p + n * radius, n, {-1, -.15, .1}, coat, 12);
  }
  for (int side : {-1, 1})
    for (int fore : {0, 1}) {
      V root = (fore ? chest : hip) + V{0, -2, side * (fore ? 23. : 26.)};
      F t = a + (side == 1 ? 0 : (run ? .62 : pi)) + (fore ? pi - .67 : 0);
      // During stance, cancel the host's forward displacement. Swing the
      // paw back to the next landing on a smooth arc with staggered contacts.
      F cycle = fmod(t / (2 * pi), 1.);
      F stance = run ? .38 : .58;
      F swing = sat((cycle - stance) / (1 - stance));
      F stride =
          moving * (run ? 132. : 67.) * (stance * .5 - cycle + smooth(swing));
      F lift = moving * (run ? 24 : 15) * sq(sin(pi * swing));
      V foot = {root.x + stride + side * 11 + (fore ? 7 : -9) + down * 17 +
                    fore * stretch * 35,
                8 + lift, root.z + side * 3};
      if (action == 15)
        foot.y += 12 * sq(sin(2 * a)) *
                  max(0., sin(2 * a + side * pi * .5 + fore * pi));
      if (fore) {
        foot = foot +
               V{dig * (19 + sin(4 * a + side * pi / 2) * 13) + play * 28,
                 dig * (14 + cos(4 * a + side * pi / 2) * 12) + play * 33, 0};
        foot = mix(foot, skull + V{side * 11. + 15, -39 + sin(4 * a) * 3, 41},
                   eat);
      } else if (side == 1)
        foot = mix(foot, skull + V{-43., -13 + 9 * sin(6 * a), 21}, scratch);
      V knee = mix(root, foot, .48) + V{fore ? -10. : 16., 6, side * 5.};
      if (fore)
        knee = mix(knee, chest + V{18, -22, 29 + side * 18.}, eat);
      V heel = mix(knee, foot, .65) + V{fore ? 1. : -14., 3, 0};
      F shade = side == 1 ? .96 : .55;
      limb(root, knee, fore ? 17 : 24, fore ? 11 : 16, ash * .70, shade);
      limb(knee, heel, fore ? 11 : 16, 8, coal * 1.60, shade);
      limb(heel, foot, 8, 6, coal, shade);
      // Round the carpus and hock and continue the guard hairs around the
      // stifle.
      skin(4200, [&](V n) {
        hair(knee + n * (fore ? 11. : 16.), n, {-.22, -1, .05},
             ash * (.59 * shade), 4);
      });
      skin(2200, [&](V n) {
        hair(heel + n * 8, n, {.2, -1, .06}, coal * (1.25 * shade), 3);
      });
      for (int digit = -2; digit <= 2; digit++)
        skin(700, [&](V n) {
          V p = foot + V{6 + 10 * n.x - abs(digit) * 1.2, 4.8 * n.y - 1,
                         digit * 3.5 + 2.4 * n.z};
          hair(p, n, {1, 0, 0}, n.x > .89 ? ash : coal, 1.3);
        });
    }
  // Humped back, flanks, throat and bib follow two spine joints.
  skin(135000, [&](V n) {
    F t = .5 + .5 * n.x;
    V p = mix(hip, chest, t) +
          V{37 * n.x, 9 + (.5 - t) * 12 + n.y * (45 + breath * 1.7 - 16 * down),
            n.z * (45 + breath)};
    V c = mix(ash * 1.08, coal, sat(n.y * .76 + .14) * .73);
    c = mix(c, milk, sat((t - .69) * 3) * sat(.65 - n.y));
    hair(p, n, {-1, -.55, .18}, c, 10 + 4 * n.y, .61);
  });
  limb(chest, skull, 34, 28, ash, 1);
  if (action == 15) {
    skull = swivel(skull);
    skull.x += 30 * turnSin;
    turnCos = 1;
    turnSin = 0;
    yaw *= 1 - turn;
    tilt *= 1 - turn;
  }
  face(max({down, pet, smooth((.055 - abs(phase - .75)) / .038)}),
       1.2 * wave + 3 * pet, eat * 2 * sin(4 * a) + sniff * 1.4 * sin(5 * a));
}
int main(int argc, char **argv) {
  int frames = atoi(argv[2]);
  for (int i = 0; i < frames; i++) {
    pose(atoi(argv[1]), F(i) / frames);
    fwrite(rgba, 1, sizeof rgba, stdout);
  }
}
