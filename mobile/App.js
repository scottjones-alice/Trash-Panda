import React, { useEffect, useState, useRef } from "react";
import {
  AppState,
  Alert,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
  useWindowDimensions,
  Switch,
} from "react-native";
import { StatusBar } from "expo-status-bar";
import { CameraView, useCameraPermissions } from "expo-camera";
import { Image } from "expo-image";
import * as Crypto from "expo-crypto";
import Storage from "@react-native-async-storage/async-storage";
import sheets from "./poses/index";
import clips from "./poses/clips.json";
const { pull, valid } = require("./sync.cjs");

const { nextAction } = require("./behavior.cjs");
const slot = "trashpanda.profile.v1";
function Button({ title, onPress, selected = false }) {
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [
        s.btn,
        selected && s.active,
        pressed && { opacity: 0.6 },
      ]}
    >
      <Text style={[s.label, selected && { color: "#fff" }]}>{title}</Text>
    </Pressable>
  );
}
function Habitat({ scene, width, pet, advance }) {
  const [frame, set] = useState(0);
  const [ready, loaded] = useState(false);
  const clip = scene.action === 15 ? 6 : scene.action;
  const index = scene.action === 15 ? 29 - frame : frame;
  useEffect(() => {
    if (!ready) return;
    let step = 0;
    const timer = setInterval(() => {
      if (++step < 30) set(step);
      else {
        clearInterval(timer);
        advance(scene);
      }
    }, clips[clip].ms);
    return () => clearInterval(timer);
  }, [ready]);
  const h = width * 0.75;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel="Pet raccoon"
      onPress={pet}
      style={{ width, height: h, overflow: "hidden", alignSelf: "center" }}
    >
      <Image
        source={sheets[clip]}
        cachePolicy="memory-disk"
        contentFit="fill"
        transition={0}
        onLoad={() => loaded(true)}
        style={{
          width: 6 * width,
          height: 5 * h,
          position: "absolute",
          left: -(index % 6) * width,
          top: -Math.floor(index / 6) * h,
        }}
      />
    </Pressable>
  );
}
export default function App() {
  const [profile, store] = useState(null);
  const [scene, show] = useState({ action: 0, key: 0 });
  const [active, foreground] = useState(true);
  const [scan, camera] = useState(false);
  const [permission, request] = useCameraPermissions();
  const [code, input] = useState("");
  const [busy, working] = useState(false);
  const lock = useRef(false);
  const [error, report] = useState("");
  const latest = useRef(null);
  const width =
    Math.floor(Math.min(useWindowDimensions().width - 48, 360) / 4) * 4;
  useEffect(() => {
    const sub = AppState.addEventListener("change", (state) =>
      foreground(state === "active"),
    );
    Storage.getItem(slot)
      .then((raw) => {
        const v = raw
          ? JSON.parse(raw)
          : {
              friend: {
                ID: Crypto.randomUUID().replace(/-/g, ""),
                Name: "Pip",
                Curiosity: 62,
                Sleepiness: 45,
              },
              mood: "Curious",
              quiet: false,
            };
        if (!valid(v.friend)) throw Error();
        store(v);
      })
      .catch(() =>
        report("Unable to read your profile. Local data has been preserved."),
      );
    return () => sub.remove();
  }, []);
  useEffect(() => {
    latest.current = profile;
    if (profile && valid(profile.friend))
      Storage.setItem(slot, JSON.stringify(profile)).catch(() =>
        report("Changes could not be saved."),
      );
  }, [profile]);
  if (!profile)
    return (
      <View style={s.base}>
        <Text style={s.body}>{error || "Waking up…"}</Text>
      </View>
    );
  const f = profile.friend;
  function update(patch) {
    store((p) => ({ ...p, ...patch }));
  }
  function change(patch) {
    store((p) => ({ ...p, friend: { ...p.friend, ...patch } }));
  }
  function react(action, mood) {
    show((old) => ({ action, key: old.key + 1 }));
    update({ mood });
  }
  function advance(previous) {
    const next = nextAction(previous.action, latest.current);
    show((old) =>
      old.key === previous.key ? { action: next, key: old.key + 1 } : old,
    );
  }
  async function connect(token) {
    if (lock.current) return;
    lock.current = true;
    working(true);
    camera(false);
    input("");
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 8000);
    try {
      const incoming = await pull(
        token,
        await Crypto.getRandomBytesAsync(24),
        async (url, body) => {
          const response = await fetch(url, {
            method: "POST",
            body,
            signal: controller.signal,
          });
          if (!response.ok) throw Error();
          return response.text();
        },
      );
      Alert.alert(
        "Welcome " + incoming.Name + "?",
        "Replace local identity and traits with the desktop copy? This cannot be undone.",
        [
          { text: "Cancel", style: "cancel" },
          {
            text: "Import",
            onPress: () => update({ friend: incoming, mood: "Curious" }),
          },
        ],
      );
    } catch {
      Alert.alert(
        "Could not import",
        "Check local network permissions and Wi-Fi, then create a new invitation.",
      );
    } finally {
      clearTimeout(timer);
      lock.current = false;
      working(false);
    }
  }
  const pet = () => react(3, "Content");
  const cycle = (x) => (x >= 80 ? 20 : x < 50 ? 50 : 80);
  return (
    <ScrollView
      style={{ backgroundColor: "#f6f3ea" }}
      keyboardShouldPersistTaps="handled"
      contentContainerStyle={s.base}
    >
      <StatusBar style="dark" />
      <Text style={s.kicker}>TRASH PANDA / DEN 01</Text>
      <View style={s.row}>
        <Text numberOfLines={1} style={s.title}>
          {f.Name}
        </Text>
        <Text style={s.badge}>{profile.mood}</Text>
      </View>
      <View style={s.den}>
        {active && !scan && (
          <Habitat
            key={scene.key}
            scene={scene}
            width={width}
            pet={pet}
            advance={advance}
          />
        )}
        <Text style={s.caption}>
          {
            [
              "Resting",
              "Walking",
              "Sleeping",
              "Enjoying a scratch",
              "Running",
              "Sitting",
              "Waking up",
              "Stretching",
              "Looking around",
              "Sniffing",
              "Breathing",
              "Scratching",
              "Eating",
              "Rummaging",
              "Playing",
              "Settling in",
            ][scene.action]
          }
        </Text>
      </View>
      <View style={s.row}>
        <Button selected title="Pet" onPress={pet} />
        <Button title="Feed" onPress={() => react(12, "Satisfied")} />
        <Button title="Play" onPress={() => react(14, "Playful")} />
      </View>
      <Text style={s.heading}>Companion</Text>
      <TextInput
        accessibilityLabel="Name"
        style={s.input}
        value={f.Name}
        maxLength={48}
        onChangeText={(v) => change({ Name: v })}
        onEndEditing={(e) =>
          change({ Name: e.nativeEvent.text.trim() || "Pip" })
        }
      />
      <View style={s.row}>
        <Button
          title={"Curiosity  " + f.Curiosity + "%"}
          onPress={() => change({ Curiosity: cycle(f.Curiosity) })}
        />
        <Button
          title={"Sleepiness  " + f.Sleepiness + "%"}
          onPress={() => change({ Sleepiness: cycle(f.Sleepiness) })}
        />
      </View>
      <View style={s.row}>
        <Text style={s.body}>Quiet mode</Text>
        <Switch
          value={profile.quiet}
          onValueChange={(quiet) => {
            update({ quiet });
            show((old) => ({ action: 0, key: old.key + 1 }));
          }}
        />
      </View>
      <Text style={s.heading}>From your desktop</Text>
      <Text style={s.body}>
        On the same Wi-Fi, open Pair.exe. Scan its one-use code to import a copy
        of your raccoon.
      </Text>
      {scan && active && (
        <CameraView
          style={{ height: 260 }}
          barcodeScannerSettings={{ barcodeTypes: ["qr"] }}
          onBarcodeScanned={(e) => connect(e.data)}
        />
      )}
      <View style={s.row}>
        <Button
          title={scan ? "Stop scanning" : "Scan invitation"}
          onPress={async () => {
            if (scan) camera(false);
            else if (permission?.granted || (await request()).granted)
              camera(true);
          }}
        />
      </View>
      <TextInput
        placeholder="Or enter a tp1 invitation"
        autoCapitalize="none"
        autoCorrect={false}
        secureTextEntry
        value={code}
        onChangeText={input}
        style={s.input}
      />
      {code !== "" && (
        <Button selected title="Import" onPress={() => connect(code)} />
      )}
      <Text style={s.body}>{busy ? "Authenticating…" : error}</Text>
    </ScrollView>
  );
}
const s = StyleSheet.create({
  base: {
    paddingHorizontal: 20,
    paddingTop: 68,
    paddingBottom: 60,
    gap: 14,
    backgroundColor: "#f6f3ea",
  },
  kicker: {
    fontSize: 12,
    letterSpacing: 2,
    color: "#426957",
    fontWeight: "800",
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 9,
    justifyContent: "space-between",
  },
  title: {
    fontWeight: "800",
    fontSize: 38,
    flex: 1,
    color: "#173d34",
    letterSpacing: -1,
  },
  badge: {
    backgroundColor: "#faddab",
    paddingHorizontal: 16,
    paddingVertical: 8,
    borderRadius: 20,
    color: "#654119",
    fontWeight: "600",
  },
  den: {
    backgroundColor: "#d8e4d6",
    borderRadius: 32,
    paddingBottom: 18,
    overflow: "hidden",
  },
  caption: {
    textAlign: "center",
    color: "#345949",
    fontSize: 15,
    fontWeight: "600",
  },
  btn: {
    backgroundColor: "#e3e6db",
    padding: 14,
    borderRadius: 20,
    flexGrow: 1,
    alignItems: "center",
    minHeight: 48,
    flexShrink: 1,
  },
  active: { backgroundColor: "#235a49" },
  label: { fontSize: 15, fontWeight: "600", color: "#184035" },
  heading: { fontSize: 23, fontWeight: "700", color: "#193c30", marginTop: 14 },
  input: {
    fontSize: 17,
    borderRadius: 16,
    backgroundColor: "#fff",
    color: "#1c4031",
    padding: 15,
  },
  body: { fontSize: 16, lineHeight: 23, color: "#365046" },
});
