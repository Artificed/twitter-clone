FROM python:3.10.9-slim

WORKDIR /app

COPY requirements.txt .

RUN pip install --no-cache-dir --trusted-host pypi.python.org -r requirements.txt

COPY . .

EXPOSE 5001

ENV PYTHONUNBUFFERED=1

CMD ["python", "app.py"]