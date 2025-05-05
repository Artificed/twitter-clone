import pickle
from flask import Flask, request, jsonify
import os

VECTORIZER_PATH = "vectorizer.pkl"
CLASSIFIER_PATH = "classifier.pkl"

app = Flask(__name__)

vectorizer = None
classifier = None

if os.path.exists(VECTORIZER_PATH) and os.path.exists(CLASSIFIER_PATH):
    try:
        with open(VECTORIZER_PATH, "rb") as f:
            vectorizer = pickle.load(f)

        with open(CLASSIFIER_PATH, "rb") as f:
            classifier = pickle.load(f)

        print("Vectorizer and Classifier loaded successfully using pickle.")
    except Exception as e:
        print(f"Error loading models with pickle: {e}")
        vectorizer = None
        classifier = None
else:
    print(
        f"Error: Model files not found. Ensure '{VECTORIZER_PATH}' and '{CLASSIFIER_PATH}' exist."
    )


@app.route("/predict", methods=["POST"])
def predict():
    if not vectorizer or not classifier:
        return jsonify({"error": "Models not loaded. Check server logs."}), 500

    if not request.is_json:
        return jsonify({"error": "Request must be JSON"}), 400

    data = request.get_json()
    text = data.get("text")

    if not text or not isinstance(text, str):
        return jsonify(
            {
                "error": "Missing or invalid 'text' field (must be a string) in JSON payload"
            }
        ), 400

    try:
        text_vector = vectorizer.transform([text])
        prediction = classifier.predict(text_vector)

        category_map = {-1: "Negative", 0: "Neutral", 1: "Positive"}

        predicted_code = int(prediction[0])
        predicted_label = category_map.get(predicted_code, "Unknown")

        return jsonify(
            {
                "input_text": text,
                "predicted_category_code": predicted_code,
                "predicted_category_label": predicted_label,
            }
        )

    except Exception as e:
        print(f"Error during prediction: {e}")
        return jsonify(
            {"error": "An error occurred during prediction processing."}
        ), 500


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5001, debug=True)

