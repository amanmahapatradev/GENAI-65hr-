# Data Preprocessing for GenAI

## Why Preprocessing Matters for GenAi

- Data preprocessing is the process of transforming raw data into a form that can be efficently and effectivey used for model training

## PROS

- Improved model accuracy
- Reduced bias
- Better generalization
- Faster training
- Reduced memory usage
- Reduced storage usage
- Minimizes Bias

The query of the output is directly related to the quality of the input and prompts given

## Gen AI Misconceptions

MYTH 1: LLMs can understand any data format
MYTH 2: Preprocessing isn't needed for text data
MYTH 3: We can just dump our documents into RAG(Retrieval Augmented Generation)

## Data Quality Assistant

High quality data is the backbone of successful AI initatives.

Data quality components:
-> Accuray: The data crrently represents the real-world condition.
-> Completeness(missing values): All necessary data points are present.
-> Consistency(standardisation): Data doesn't contradict itself across different data sets.
-> Timeliness: The data is up-to-date and relevant for the task.

## Data Preparation Best Practices

1. Data Clensing
    a. Remove Duplicates
    b. Handle Missing Data
    c. Remove Noise (Random errors or inconsistencies)
    d. Handle Outliers(Outliers can be removed, transformed)
2. Data Prepocessing
    a. Encoding categorical variables
    b. Scalling numerical data(data normalization and standardisation)
    c. Spelling the data into training, validation and test sets
3. Feature Engineering
4. Data Learning and Annotation
5. Data Privacy

Use case: Building a Japanese Pronunciation AI Coach - We're building an AI that helps students perfect their Japanese pronunciation .

## Data Cleansing - Garbage In, Garbage Out

If raw input data is flawed, even the most advanced GenAI model will learn or retrieve flawed patterns (**Garbage In, Garbage Out**). Clean data improves accuracy, reduces hallucinations, and makes training and RAG retrieval reliable.

1. **Remove Duplicates**
   - **What it is:** Identifying and removing exact or near-identical records, documents, or chunks.
   - **Why it matters for GenAI:** Duplicate text biases token probabilities, causes repetitive outputs, and wastes context-window space in RAG.
   - **Example:** Removing repeated audio transcripts or identical Japanese phrase entries from the Pronunciation Coach dataset.

2. **Missing Data**
   - **What it is:** Detecting empty fields, incomplete sentences, or missing labels and either filling them (imputation) or dropping unusable rows.
   - **Why it matters for GenAI:** Incomplete records break structured training pairs and lead to inaccurate or empty model responses.
   - **Example:** Dropping or fixing audio clips that lack matching Japanese/romaji transcripts or pronunciation scores.

3. **Noise**
   - **What it is:** Random errors, HTML tags, broken encoding (mojibake), typos, background static, or irrelevant boilerplate text.
   - **Why it matters for GenAI:** Noise confuses tokenizers and embeddings, lowering retrieval precision and model output quality.
   - **Example:** Stripping navigation menus, timestamps, or background noise from student speech recordings before transcription.

4. **Outliers**
   - **What it is:** Extreme or abnormal values that deviate far from expected patterns (handled by removing, capping, or transforming them).
   - **Why it matters for GenAI:** Outliers distort data distributions, skew scoring thresholds, and destabilize model fine-tuning.
   - **Example:** Filtering out corrupted 0-second or 10-minute silent recordings from a dataset of 3-second Japanese pronunciation samples.

## Data Preprocessing

1. Encoding JPLT phrase levels
2. Standardizing speeds
3. Normalization of speaking scores
4. Tokenization & Embedding
    a. 4/5 , 85% , 10/25 -> converted to percentages for a consistent format

## Data Set Spelling

1.TRAINING SET (70%)
    Used for: Training the AI
    Example: 700 pronuncation recordings
    Data set includes common phrases, Various student acents. Different proficency levels

2.VALIDATION SET (15%)
    Used for: Evaluating the model
    Example: 150 pronunciation recordings
    Data set includes common phrases, Various student acents. Different proficency levels

3.TEST SET (15%)
    Used for: Testing the model
    Example: 150 pronunciation recordings
    Data set includes common phrases, Various student acents. Different proficency levels

## Feature Engineering

Feature engineering is the process of transforming raw data into meaningful, structured inputs (features) that help an AI model learn patterns more effectively. In GenAI and audio-based coaching, strong features turn raw signals into actionable context.

1. **Domain-Specific Audio & Speech Features**
   - **Pitch Accent Contours:** Extracting high/low pitch curves across morae so the model can detect subtle errors (e.g., *hashi* bridge vs. chopsticks).
   - **Speech Rate & Pause Ratios:** Measuring syllables/morae per second and silence gaps to spot hesitation or unnatural rhythm.
   - **Phoneme Confidence Scores:** Calculating per-sound alignment scores from speech-to-text output to pinpoint exact mispronounced characters (such as `し` vs. `つ` or `ら` vs. `だ`).

2. **Text & Metadata Features for GenAI / RAG**
   - **Difficulty & JLPT Level Tags:** Adding structured metadata (e.g., `JLPT_N5`, `polite_form`, `verb_type`) to improve RAG filtering and personalized feedback.
   - **Error History Context:** Summarizing a student's recurring mistake patterns as prompt context so the AI coach tailors hints instead of giving generic advice.

3. **Why It Matters**
   - Reduces model confusion by highlighting the signals that actually matter.
   - Improves grading accuracy and feedback relevance with less training data.

## Data Labeling and Annotation for GenAI

Data labeling and annotation are the processes of adding relevant tags, attributes, or metadata to raw data to make it understandable for AI models. In GenAI, especially for specialized tasks like language learning or domain-specific content, high-quality annotations ensure the model learns the right patterns and avoids generating incorrect or irrelevant output.

1. **Types of Data Labeling & Annotation**

   - **Text Annotation:**
     - **Semantic Tagging:** Marking keywords, topics, intent, and relationships between entities.
     - **Sentiment Analysis:** Labeling text with emotional tones (positive, negative, neutral).

   - **Image Annotation:**
     - **Bounding Boxes:** Drawing boxes around objects to identify their location.
     - **Image Segmentation:** Pixel-level labeling of different regions.

   - **Audio & Speech Annotation:**
     - **Transcription:** Converting speech to text.
     - **Speaker Identification:** Marking who is speaking.
     - **Emotion & Tone Tagging:** Labeling emotional content or speaking style.

2. **Importance in GenAI**
   - **Training Data:** Provides ground truth for supervised learning.
   - **RAG Enhancement:** Allows for more precise retrieval of relevant information.
   - **Content Moderation:** Helps models identify and filter inappropriate content.
   - **Personalization:** Enables models to tailor responses based on user profiles.

3. **Best Practices**
   - **Clear Guidelines:** Establish consistent annotation instructions.
   - **Quality Control:** Use multiple annotators and review processes.
   - **Domain Experts:** Employ subject matter experts for specialized datasets.
   - **Iterative Improvement:** Continuously refine labels based on model performance.

4. **Tools & Platforms**
   - **Labelbox:** A comprehensive platform for various data types.
   - **Scale AI:** Provides data labeling services and tools.
   - **Amazon SageMaker Ground Truth:** AWS service for labeling large datasets.
   - **Doccano:** An open-source text annotation tool.

5. **Ethical Considerations**
   - **Bias:** Ensure diverse representation in training data.
   - **Privacy:** Handle sensitive information responsibly.
   - **Fair Compensation:** Pay annotators fairly for their work.

## Data Privacy & Security in GenAI

Protecting sensitive user data is critical when training, fine-tuning, or prompting Generative AI systems. Because GenAI models can memorize training inputs or surface retrieved documents, privacy and security must be enforced before data ever reaches the model.

1. **PII Removal & Anonymization**
   - **What it is:** Detecting and masking Personally Identifiable Information (names, emails, phone numbers, IDs, or voice biometrics) during preprocessing.
   - **Example:** Replacing student names and account IDs with anonymized IDs before storing pronunciation recordings.

2. **Access Control & Data Isolation (RAG)**
   - **What it is:** Enforcing role-based permissions so retrieval systems only fetch documents a user is authorized to see.
   - **Why it matters:** Prevents cross-user data leakage where one student's feedback or recordings appear in another student's session.

3. **Encryption & Secure Storage**
   - **What it is:** Encrypting datasets at rest and in transit, and storing voice or text logs in secure, self-hosted or compliant infrastructure.
   - **Why it matters:** Keeps proprietary learning materials and student audio safe from unauthorized access.

4. **Copyright & Data Governance**
   - **What it is:** Tracking data lineage, licensing, and consent before adding materials to training sets or knowledge bases.
   - **Why it matters:** Avoids copyright violations and complies with privacy laws (such as GDPR) including data retention and deletion requests.

5. **Prompt Injection & Output Filtering**
   - **What it is:** Treating user inputs as untrusted data and filtering outputs so prompts cannot trick the AI into revealing system instructions or private records.

## Key Takeaways

1. Quality First "Good preprocessing = Better AI"
2. Consistency Matters "Standardize your process"
3. Privacy Always "Protect user data for data one"
4. Document Everything "Future you will thank you"
