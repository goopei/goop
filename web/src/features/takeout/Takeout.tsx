import { useState } from "react";
import "./Takeout.css";

const MOODS = ["Thai", "Pizza", "Sushi", "Surprise me"];

// shortcut: a static form with nothing behind it, replace when goop can place orders.
export default function Takeout({ prompt }: { prompt: string }) {
  const [mood, setMood] = useState(MOODS[0]);
  return (
    <section className="takeout" aria-labelledby="takeout-question">
      <header>
        <p>You said “{prompt}”</p>
        <h1 id="takeout-question">What are you in the mood for?</h1>
      </header>
      <div className="takeout-moods" role="group" aria-labelledby="takeout-question">
        {MOODS.map((option) => (
          <button
            key={option}
            type="button"
            aria-pressed={option === mood}
            onClick={() => setMood(option)}
          >
            {option}
          </button>
        ))}
      </div>
      <footer>
        <dl>
          <div>
            <dt>Deliver to</dt>
            <dd>Home</dd>
          </div>
          <div>
            <dt>For</dt>
            <dd>2 people</dd>
          </div>
          <div>
            <dt>Budget</dt>
            <dd>Not set</dd>
          </div>
        </dl>
        <button type="button" className="takeout-find">
          Find places
        </button>
      </footer>
    </section>
  );
}
