model SpeedGain "线速度比例换算"
  parameter Real gain(unit="1") = 2 "无量纲增益";
  input Real inputSpeed(unit="m/s") "输入线速度";
  output Real outputSpeed(unit="m/s") "输出线速度";
equation
  outputSpeed = gain * inputSpeed;
end SpeedGain;
