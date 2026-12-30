export const helpContentHTML = `
<h2>Camera Placement</h2>
<p>
	Position your camera at eye level and ensure your face is fully visible.
	<!--
Placing the camera above the screen is recommended.


 Above or below the screen is fine but you should be centered so the pointer doesn't move left/right too much when you want it to go up or down

    In particular, you should be in line with the camera, such that your face appears head-on when looking comfortably at the center of the screen
        A guide could show your head rotation
        Calibration for an off-center camera should be possible (or explicitly using your head rotation instead of a projected position)

If the camera is above, leaning forward generally moves the pointer down
If the camera is below, leaning forward generally moves the pointer up


	-->
</p>
<h2>Lighting</h2>
<p>
	Good lighting is very important for accurate head tracking.
</p>
<p>
	Make sure your face is well-lit and avoid strong backlighting.
</p>
<p>
	When cameras compensate for low light, the tiny image details needed for accurate tracking can be lost, even if the image appears bright enough.
</p>
<p>
	A lamp can go a long way!
</p>
<!-- <p>
	Also, since our eyes also compensate for low light, it can be hard to notice the difference between full daylight and indoor lighting, but typically there's an order of magnitude difference.
</p> -->
<!-- (not sure how to concisely say how eyes adjusting can make it hard to notice low light conditions, but a diagram of light intensities could help) -->
<!-- (illustrations of backlighting vs front lighting would also be nice) -->
<h2>Calibration</h2>
<p>
	Tracky Mouse uses a combination of Point Tracking (2D) and Head Tilt (3D).
	The Point Tracking is good for detecting small movements,
	while Head Tilt <!--provides an absolute mapping of head position to screen position. -->
	avoids drift over time.
</p>
<p>
	The following steps assume <b>Movement mode</b> is set to <b>Direct</b>.
</p>
<ol>
<li>Set "Tilt influence" to the minimum, so it uses only Point Tracking (2D).</li>
<li>Adjust the sensitivity and acceleration under "Point tracking" until it feels comfortable to point at any location on the screen.</li>
<li>Set "Tilt influence" to the maximum, so it uses only Head Tilt (3D).</li>
<li>Adjust the settings under "Head tilt calibration" until it feels comfortable to point at any location on the screen.</li>
<li>Adjust "Tilt influence" to find a balance between Point Tracking and Head Tilt.</li>
</ol>
<h3>A few more tips:</h3>
<p>
	For point tracking, higher acceleration makes it smoother and more stable.
	It helps to keep the mouse in one spot.
</p>
<p>
	However, with the joystick and D-pad style movement modes, you may want less acceleration, since in that case it doesn't steady the mouse, but rather the virtual joystick position.
	And a steady joystick position may mean the mouse keeps moving.
</p>
<!-- "Motion threshold" is now an advanced setting, so shouldn't need specific warning against its usage here -->
<!-- <p>
	The "Motion threshold" setting is not recommended unless you <em>really</em> need to keep the mouse steady.
	Usually high "Acceleration" can steady the mouse enough.
	It's especially not recommended in the joystick and D-pad style movement modes.
</p> -->
<h2>Troubleshooting camera access</h2>
<p>
	If there's a problem accessing the camera, try the following:
</p>
<ul>
<li>Make sure the correct camera is selected in <b>Video > Camera source</b>.</li>
<li>
	Check if another application is using it.
	If there's an activity light on the camera, this is a strong clue that it is currently in use.
	<!-- Tracky Mouse should also say if the camera is in use. Though the camera error messages aren't always accurate. -->
</li>
<li>Try unplugging and plugging it back in (if it's an external camera).</li>
<li>Check if you can use your camera with another application.</li>
<!-- ...but make sure to stop that application's usage afterward...? -->
<li>On Linux, installing <code>guvcview</code> can magically fix a webcam not showing up. (<a target="_blank" href="https://forums.linuxmint.com/viewtopic.php?t=131011">source</a>)</li>
<li>Restart the computer if needed.</li>
</ul>
<h2>Using the camera in other apps</h2>
<p>
	By default, Windows only lets one application use a camera at a given time.
</p>
<p>
	In Windows 11, there's a setting to allow multiple apps to use the camera at once.
</p>
<p>
	To enable it:
</p>
<ul>
<li>First, close any apps that are currently using the camera.</li>
<li>Open the Windows Settings app.</li>
<li>Go to <b>Bluetooth & devices > Camera</b>.</li>
<li>Select your camera.</li>
<li>Click <b>Edit</b> next to <b>Advanced camera options</b>.</li>
<li>Turn on <b>Allow multiple apps to use the camera at the same time</b>.</li>
<li>Recommended: choose a lower camera resolution from the <b>Media type</b> dropdown, if performance becomes an issue. Note that this will affect the quality for other uses of the camera as well, such as video calling.</li>
<li>Hit <b>Apply</b>.</li>
</ul>
<h2>Troubleshooting limited cursor range</h2>
<p>
	If the cursor isn't able to reach the bottom and right edges of the screen,
	it may be a display scaling issue.
</p>
<p>
	In most cases, display scaling should be detected automatically. If it's not, try the following:
</p>
<ul>
<li>Enable <b>General > Show advanced settings</b>.</li>
<li>Set the <b>Cursor Movement > Display scaling factor</b> to match your system's display scaling. Note that this is not a percentage; 125% should be entered as "1.25", for example.</li>
</ul>
`;