FROM python:3.13-slim
WORKDIR /app
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
COPY service.py experiment.py telemetry.py /app/
USER 65532:65532
CMD ["python", "service.py"]
