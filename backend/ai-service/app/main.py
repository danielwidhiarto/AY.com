from flask import Flask, request, jsonify
import joblib
import os
from flask_cors import CORS

app = Flask(__name__)
CORS(app) 


# Load model and vectorizer
model = joblib.load('model/harmful_message_model.pkl')
vectorizer = joblib.load('model/tfidf_vectorizer.pkl')

@app.route('/predict', methods=['POST'])
def predict():
    data = request.json
    message = data.get('message')
    if not message:
        return jsonify({'error': 'No message provided'}), 400

    X = vectorizer.transform([message])
    prediction = model.predict(X)[0]
    label = 'harmful' if prediction == 1 else 'safe'

    return jsonify({'result': label})

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)
