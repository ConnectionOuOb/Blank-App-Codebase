use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};

pub const MIN_RESOLUTION: u32 = 4;
pub const MAX_RESOLUTION: u32 = 24;
pub const MIN_FREQUENCY: f64 = 0.1;
pub const MAX_FREQUENCY: f64 = 8.0;

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct FieldRequest {
    pub resolution: u32,
    pub frequency: f64,
    pub phase: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Point {
    pub x: f64,
    pub y: f64,
    pub z: f64,
    pub value: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Scene {
    pub resolution: u32,
    pub frequency: f64,
    pub phase: f64,
    pub point_count: usize,
    pub value_min: f64,
    pub value_max: f64,
    pub points: Vec<Point>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ComputeError {
    ResolutionOutOfRange,
    FrequencyOutOfRange,
    PhaseNotFinite,
}

impl ComputeError {
    pub fn code(&self) -> &'static str {
        match self {
            Self::ResolutionOutOfRange => "RESOLUTION_OUT_OF_RANGE",
            Self::FrequencyOutOfRange => "FREQUENCY_OUT_OF_RANGE",
            Self::PhaseNotFinite => "PHASE_NOT_FINITE",
        }
    }

    pub fn message(&self) -> &'static str {
        match self {
            Self::ResolutionOutOfRange => "resolution must be an integer from 4 to 24",
            Self::FrequencyOutOfRange => "frequency must be a finite number from 0.1 to 8.0",
            Self::PhaseNotFinite => "phase must be a finite number",
        }
    }
}

pub fn validate(req: &FieldRequest) -> Result<(), ComputeError> {
    if req.resolution < MIN_RESOLUTION || req.resolution > MAX_RESOLUTION {
        return Err(ComputeError::ResolutionOutOfRange);
    }
    if !req.frequency.is_finite()
        || req.frequency < MIN_FREQUENCY
        || req.frequency > MAX_FREQUENCY
    {
        return Err(ComputeError::FrequencyOutOfRange);
    }
    if !req.phase.is_finite() {
        return Err(ComputeError::PhaseNotFinite);
    }
    Ok(())
}

pub fn sample_field(req: &FieldRequest) -> Result<Scene, ComputeError> {
    validate(req)?;

    let n = req.resolution as usize;
    let mut points = Vec::with_capacity(n * n * n);
    let mut value_min = f64::INFINITY;
    let mut value_max = f64::NEG_INFINITY;
    let denom = (n.saturating_sub(1)).max(1) as f64;

    for iz in 0..n {
        for iy in 0..n {
            for ix in 0..n {
                let x = (ix as f64 / denom) * 2.0 - 1.0;
                let y = (iy as f64 / denom) * 2.0 - 1.0;
                let z = (iz as f64 / denom) * 2.0 - 1.0;
                let value = field_value(x, y, z, req.frequency, req.phase);
                value_min = value_min.min(value);
                value_max = value_max.max(value);
                points.push(Point { x, y, z, value });
            }
        }
    }

    Ok(Scene {
        resolution: req.resolution,
        frequency: req.frequency,
        phase: req.phase,
        point_count: points.len(),
        value_min,
        value_max,
        points,
    })
}

pub fn token_matches(provided: &str, expected: &str) -> bool {
    if expected.is_empty() {
        return false;
    }
    let left = Sha256::digest(provided.as_bytes());
    let right = Sha256::digest(expected.as_bytes());
    let mut diff = 0u8;
    for (a, b) in left.iter().zip(right.iter()) {
        diff |= a ^ b;
    }
    diff == 0
}

fn field_value(x: f64, y: f64, z: f64, frequency: f64, phase: f64) -> f64 {
    let two_pi = std::f64::consts::TAU;
    (two_pi * frequency * x + phase).sin() * (two_pi * frequency * y).cos()
        + 0.35 * (two_pi * frequency * z * 0.5 + phase).sin()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sample_req() -> FieldRequest {
        FieldRequest {
            resolution: 8,
            frequency: 1.5,
            phase: 0.25,
        }
    }

    #[test]
    fn samples_are_deterministic() {
        let a = sample_field(&sample_req()).unwrap();
        let b = sample_field(&sample_req()).unwrap();
        assert_eq!(a, b);
        assert_eq!(a.point_count, 8 * 8 * 8);
        assert!(a.value_min.is_finite());
        assert!(a.value_max.is_finite());
        assert!(a.value_min <= a.value_max);
    }

    #[test]
    fn rejects_out_of_range_resolution() {
        let mut req = sample_req();
        req.resolution = 3;
        assert_eq!(
            sample_field(&req).unwrap_err(),
            ComputeError::ResolutionOutOfRange
        );
        req.resolution = 25;
        assert_eq!(
            sample_field(&req).unwrap_err(),
            ComputeError::ResolutionOutOfRange
        );
    }

    #[test]
    fn rejects_non_finite_inputs() {
        let mut req = sample_req();
        req.frequency = f64::NAN;
        assert_eq!(
            sample_field(&req).unwrap_err(),
            ComputeError::FrequencyOutOfRange
        );
        req = sample_req();
        req.phase = f64::INFINITY;
        assert_eq!(sample_field(&req).unwrap_err(), ComputeError::PhaseNotFinite);
    }

    #[test]
    fn token_compare_is_length_safe() {
        assert!(token_matches("secret-token", "secret-token"));
        assert!(!token_matches("secret-token", "secret-tokEn"));
        assert!(!token_matches("short", "much-longer-token"));
        assert!(!token_matches("anything", ""));
    }
}
