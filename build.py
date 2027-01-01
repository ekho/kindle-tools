import os
import shutil
import sys
import gzip
import hashlib
import io
import json
import subprocess
import tarfile
from pathlib import Path

src = Path("src")
labels = {
    "absent": "Служба HID не установлена",
    "api": "HID • API недоступен",
    "stopped": "HID выключен • статус пульта неизвестен",
    "offline": "HID работает • Kobo Remote отключён",
    "online": "HID работает • Kobo Remote подключён",
    "waiting": "Kobo Remote подключён • HID не готов",
    "missing": "Приложение не найдено",
    "failed": "Не удалось запустить приложение",
}
version = os.environ.get("VERSION") or subprocess.check_output(
    ["python3", "version.py"], text=True).strip()
manifest = json.loads((src / "manifest.json.in").read_text())
manifest["version"] = list(map(int, version.split(".")))
buttons = [
    ("BT Manager", "Подключение пульта и других устройств Bluetooth"),
    ("Button Mapper", "Настройка действий кнопок пульта"),
    ("KOReader", "Чтение книг и просмотр файлов"),
    ("Jobman", "Управление Kindle, USB и SSH"),
]
fonts = "/System/Library/Fonts/Supplemental/"


def render(name, height, commands):
    subprocess.run(["magick", "-size", f"1236x{height}", "xc:white",
                    "-gravity", "NorthWest", "-fill", "black", *commands,
                    "-alpha", "off", "-threshold", "55%", "-strip", "-define", "png:exclude-chunk=all",
                    str(Path("ui") / (name + ".png"))], check=True)


def text(value, x, y, size, font="Arial"):
    return ["-font", fonts + font + ".ttf", "-gravity", "North" if x == 0 else "NorthWest",
            "-pointsize", str(size), "-annotate", f"+{x}+{y}", value]


def lines(path, width):
    return ["-stroke", "black", "-strokewidth", str(width), "-fill", "none",
            "-draw", path, "-stroke", "none", "-fill", "black"]


update_labels = {"updating": "Обновление…", "updated": "Обновлено", "update-error": "Сбой обновления"}


def update_assets():
    base = ["-size", "600x120", "xc:white", "-fill", "black", "-draw",
            "roundrectangle 1,1 598,118 14,14", "-fill", "white"]
    def write(name, args):
        subprocess.run(["magick", *args, "-alpha", "off", "-threshold", "55%",
                        "-strip", "-define", "png:exclude-chunk=all", "ui/"+name+".png"], check=True)
    for key, label in update_labels.items():
        write(key, base + text(label, 0, 33, 44))
    sheet = base + text("Обновить до", 32, 36, 39)
    sheet += ["(", "-fill", "white"]
    for char in "0123456789.":
        sheet += ["(", "-size", "20x56", "xc:black", "-gravity", "Center",
                  "-font", fonts+"Arial.ttf", "-pointsize", "34", "-annotate", "+0+0", char, ")"]
    write("update", sheet + ["+append", ")", "-gravity", "West", "-append"])


def render_ui():
    update_assets()
    card_assets()
    dots = " ".join(f"circle {x},{y} {x+1.5},{y}" for y in range(60,1648,76)
                    for x in range(48,1236,76)
                    if not (410 <= y < 560 or (160 <= y <= 410 and 99 <= x <= 1137) or (y < 160 and (x >= 1060 or x <= 410))
                            or (610 <= y <= 1490)
                            or (1540 <= y <= 1610 and 180 <= x <= 1056)))
    menu = ["-draw", dots]
    menu += lines("roundrectangle 58,32 395,152 14,14", 4)
    menu += text("Карточки", 119, 62, 46)
    menu += lines("roundrectangle 1076,32 1196,152 14,14", 5)
    menu += lines("line 1118,74 1154,110 line 1154,74 1118,110", 6)
    menu += text("Kindle Tools", 0, 195, 162, "Georgia")
    for key, (name, description) in zip(card_ids, buttons):
        title = text(name, 90, 47, 54, "Georgia")
        active = lines("roundrectangle 58,5 1178,193 12,12", 3)
        active += title + text(description, 92, 111, 34)
        active += lines("polyline 1118,84 1140,99 1118,114", 7)
        render(key+"-app", 200, active)
        inactive = title + text("Не установлено", 92, 111, 34)
        render(key+"-app-off", 200, inactive + lines("line 1100,99 1144,99", 4))
    render("menu", 1648, menu)
    refresh = lines("roundrectangle 1058,15 1178,135 14,14", 4)
    refresh += lines("arc 1089,46 1147,104 15,316 polyline 1118,55 1139,55 1139,34", 7)
    for name, label in labels.items():
        render(name, 150, text(label, 60, 49, 45) + refresh)


rows = {
    "visible": "В библиотеке",
    "hidden": "Скрыта",
    "hide": "Скрыть из библиотеки",
    "show": "Вернуть в библиотеку",
    "missing": "Нет карточки и сохранённой копии",
    "unknown": "Версия или файлы изменились",
    "removed": "Приложение не установлено",
    "corrupt": "Копия повреждена",
    "error": "Не удалось проверить файлы",
}
notices = {
    "choose": "Выберите изменения и нажмите «Применить»",
    "saved": "Готово. Библиотека может обновиться с задержкой",
    "problem": "Не всё применено. Проверьте состояние карточек",
}
card_ids = ("bt", "mapper", "ko", "jobman")


def card_assets():
    page = text("Карточки", 0, 60, 110, "Georgia")
    page += text("Нажмите на строку, чтобы изменить выбор.", 0, 232, 44)
    page += text("Скрытые приложения доступны в Kindle Tools.", 0, 294, 44)
    page += lines("roundrectangle 58,1400 580,1560 12,12", 4)
    page += text("Назад", 246, 1449, 48)
    page += ["-draw", "roundrectangle 656,1400 1178,1560 12,12", "-fill", "white"]
    page += text("Применить", 791, 1449, 48)
    render("cards", 1648, page)
    for name, label in notices.items():
        render(name, 150, text(label, 0, 46, 42))
    for key, (title, _) in zip(card_ids, buttons):
        for state, label in rows.items():
            selected = state in ("hide", "show")
            row = lines("roundrectangle 58,5 1178,195 12,12", 7 if selected else 3)
            row += text(title, 94, 24, 58, "Georgia") + text(label, 95, 109, 42)
            if selected:
                row += lines("polyline 1050,100 1078,128 1130,70", 11)
            elif state in ("visible", "hidden"):
                row += lines("roundrectangle 1055,65 1125,135 6,6", 4)
            render(key+"-"+state, 200, row)


files = ["update.png", *(k+".png" for k in update_labels), "cards.sh", "cards.png", *(k+".png" for k in notices),
         *(key+suffix+".png" for key in card_ids for suffix in ("-app", "-app-off")),
         *(key+"-"+state+".png" for key in card_ids for state in rows),
         "manifest.json", "install.sh", "launch.sh", "uninstall.sh",
         "KindleTools.sh", "menu", "menu.png", *(k+".png" for k in labels)]
out = Path(f"dist/kindle-tools_{version}_kindlehf.kpkg")


def package():
    raw = io.BytesIO()
    with tarfile.open(fileobj=raw, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        for name in sorted(files):
            data = (src / name).read_bytes()
            info = tarfile.TarInfo(name)
            info.mode = 0o755 if name.endswith(".sh") or name == "menu" else 0o644
            info.size = len(data)
            tar.addfile(info, io.BytesIO(data))
    return gzip.compress(raw.getvalue(), compresslevel=9, mtime=0)


if __name__ == "__main__":
    if "--render" in sys.argv:
        render_ui()
    (src/"manifest.json").write_text(json.dumps(manifest, indent=2, ensure_ascii=False)+"\n")
    for image in Path("ui").glob("*.png"):
        if image.name != "menu.png":
            shutil.copyfile(image, src/image.name)
    # Only the version footer changes between releases.
    font = fonts+"Arial.ttf" if sys.platform == "darwin" else "Liberation-Sans"
    subprocess.run([shutil.which("magick") or "convert", "ui/menu.png",
                    "-gravity", "North", "-font", font, "-pointsize", "34", "-fill", "black",
                    "-annotate", "+0+1550", f"Автовыход через 45 с   |   Made by ekho   |   v{version}",
                    "-alpha", "off", "-threshold", "55%", "-strip", "-define", "png:exclude-chunk=all",
                    "src/menu.png"], check=True)
    data = package()
    out.parent.mkdir(exist_ok=True)
    out.write_bytes(data)
    digest = hashlib.sha256(data).hexdigest() + "  " + out.name
    out.with_suffix(".kpkg.sha256").write_text(digest+"\n")
    print(digest)
    artifact = {k: manifest[k] for k in ("version", "dependencies", "supported_platforms")}
    artifact["url"] = out.name
    entry = {k: manifest[k] for k in ("name", "author", "description")}
    entry["artifacts"] = [artifact]
    # Keep the repository ID recorded by the 0.8.1 installer.
    repo = {"manifest_version": 2, "id": "kindle-tools-local", "name": manifest["name"],
            "description": manifest["description"], "packages": {manifest["id"]: entry}}
    (out.parent/"repo.json").write_text(json.dumps(repo, indent=2, ensure_ascii=False)+"\n")
