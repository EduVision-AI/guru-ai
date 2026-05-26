from fastapi import FastAPI

app = FastAPI()

@app.get("/")
def home():
    return {"message": "Guru AI Backend Running"}