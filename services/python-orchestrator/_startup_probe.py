from pathlib import Path
import traceback

try:
    from app.main import app
    Path("startup_check.txt").write_text(app.title)
except Exception:
    Path("startup_check.txt").write_text(traceback.format_exc())