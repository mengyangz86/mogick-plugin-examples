model SpeedGain
  parameter Real k = 2;
  input Real u;
  output Real y;
equation
  y = k * u;
end SpeedGain;
