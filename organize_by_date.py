import os
import re
import shutil
from datetime import datetime

# 📂 Your main documents folder
BASE_DIR = r"E:\document"  # ⚙️ change this if needed

# 🧠 Detect date (YYYYMMDD, YYYY_MM_DD, YYYY-MM-DD) from filename
def get_date_from_filename(filename):
    patterns = [
        r'(\d{4})[-_]?(\d{2})[-_]?(\d{2})',  # e.g. 20230504, 2023-05-04, 2023_05_04
        r'(\d{2})(\d{2})(\d{4})',            # e.g. 04052023
    ]
    for pattern in patterns:
        match = re.search(pattern, filename)
        if match:
            try:
                y, m, d = match.groups()
                if len(y) == 2:  # handle DDMMYYYY case
                    y, m, d = d, m, y
                return datetime(int(y), int(m), int(d))
            except ValueError:
                continue
    return None

# 🧾 Fallback: file modified date
def get_date_from_file(path):
    timestamp = os.path.getmtime(path)
    return datetime.fromtimestamp(timestamp)

# 🗂️ Main organizer
def organize_documents(base_dir):
    for root, _, files in os.walk(base_dir):
        for file in files:
            file_path = os.path.join(root, file)
            if not os.path.isfile(file_path):
                continue

            # Skip system/recycle folders
            if "$Recycle.Bin" in file_path or "System Volume Information" in file_path:
                continue

            # Extract or fallback date
            date = get_date_from_filename(file) or get_date_from_file(file_path)
            year = str(date.year)
            month = date.strftime("%m-%B")

            # Destination folder
            dest_folder = os.path.join(base_dir, year, month)
            os.makedirs(dest_folder, exist_ok=True)

            dest_path = os.path.join(dest_folder, file)

            # Avoid overwriting
            if os.path.exists(dest_path):
                name, ext = os.path.splitext(file)
                dest_path = os.path.join(dest_folder, f"{name}_copy{ext}")

            try:
                shutil.move(file_path, dest_path)
                print(f"✅ {file} → {year}/{month}")
            except Exception as e:
                print(f"❌ Error moving {file}: {e}")

    print("\n🎉 Done! All documents organized by year and month.")

if __name__ == "__main__":
    organize_documents(BASE_DIR)
