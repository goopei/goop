import { WING_PATH } from "../../assets/graphics/wingArtwork";
import "./WingMark.css";

export type WingPose = "idle" | "working" | "needs" | "open";

// The logo: a flat pair of wings whose pose says what goop is doing.
// Decorative here; the caller announces the status in text.
export default function WingMark({ pose }: { pose: WingPose }) {
  const wing = (
    <svg className="wing-mark-wing" viewBox="104 78 154 152" aria-hidden="true">
      {/* The artwork is a right wing; flip it so its root sits at the left edge. */}
      <path transform="translate(362 0) scale(-1 1)" d={WING_PATH} />
    </svg>
  );
  return (
    <span className="wing-mark" data-pose={pose}>
      <span className="wing-mark-left">{wing}</span>
      {wing}
    </span>
  );
}
