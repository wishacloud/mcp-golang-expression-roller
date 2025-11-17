# App Flow Document

## Onboarding and Sign-In/Sign-Up

When a new user arrives at the application, they first land on a simple welcome page that introduces the service and invites them to get started. From this landing page, they can click a prominent button to access the registration or login screen. On the registration screen, the user is asked to provide an email address and a password. They complete the form and submit it to create an account. Once registration is successful, they receive a confirmation email and can follow a link in that email to verify their account. After verification, they are redirected back to the login screen. On the login screen, returning users enter their email and password and submit to sign in. If a user forgets their password, they click a “Forgot Password” link which takes them to a password recovery page. There they enter their email, receive a reset link, and follow it to set a new password. At any time, the user can sign out by clicking the sign-out button located in the header. After sign-out, they return to the landing page.

## Main Dashboard or Home Page

After signing in, the user lands on the protected dashboard. The dashboard features a top navigation bar showing the app logo and the user’s profile menu. On the left side, a collapsible sidebar provides links to the main sections: the calculator tool, the dice roller tool, and the settings area. The central area shows a welcome message with an overview card guiding users to select one of the tools from the sidebar or from large cards in the main content area. The header also displays a theme toggle so users can switch between light and dark modes. From this dashboard, the user can move directly to the calculator or dice roller with a single click.

## Detailed Feature Flows and Page Transitions

### Expression Calculator Flow

When the user selects the expression calculator, the main content area replaces the overview cards with a form. The form contains a text input field labeled for mathematical expressions and a “Calculate” button. The user types an expression such as “10 * (5 - 2)” and clicks the button. The frontend component makes a call to a Next.js API route at `/api/mcp/calculate`. That API route first checks the user’s session, then forwards the expression to the Golang service running in the background. The Golang service computes the result and returns a JSON object containing the value. The Next.js route forwards that JSON back to the client. The UI then updates to display the result beneath the form. If the user submits another expression, the process repeats, and the result area updates accordingly.

### Dice Roller Flow

When the user clicks the dice roller link in the sidebar, the page transitions to show a new form. This form includes a numeric input for the number of dice, a dropdown for dice type, and a “Roll Dice” button. The user selects their desired options and clicks “Roll Dice.” The component sends these parameters to `/api/mcp/roll`. The server-side proxy verifies the session and calls the Golang dice roll endpoint. The Golang service returns an array of roll results and possibly a total. The Next.js route passes that back to the client, which renders the individual dice results and the total on screen. The user can adjust their settings and roll again as needed.

### Navigation Between Features

At any point within a tool, the user can return to the main dashboard by clicking the app logo in the header or by expanding the sidebar and choosing “Dashboard.” They can also switch between the calculator and dice roller directly via the sidebar without returning to the overview.

## Settings and Account Management

When the user clicks their profile avatar in the header, a dropdown menu appears with an option labeled “Settings.” Selecting this option navigates the user to the settings page. The settings page contains sections for personal information and theme preferences. In the personal information section, the user can update their display name and email address. If they wish to change their password, they click a “Change Password” button which expands to a subform where they enter their current password and a new password. Submitting that form updates their credentials. In the theme preferences area, the user can switch between light or dark mode and set the theme to follow the system setting. Once they submit changes, a confirmation message appears and they can click “Back to Dashboard” to resume using the tools.

## Error States and Alternate Paths

If the user enters invalid data in the calculator or dice roller forms, such as malformed expressions or out-of-range dice counts, the UI displays a clear inline error message directly beneath the input. When the user loses internet connectivity or if the Golang service is unavailable, an error banner appears at the top of the content area stating that the service is temporarily unreachable and advises them to try again later. If an API call returns an authentication error, the user is redirected to the login screen. In all error cases, the user can correct their input or retry the operation without losing previously entered data.

## Conclusion and Overall App Journey

The user journey begins at a welcoming landing page, guides the user through account creation and email verification, then directs them into a secure dashboard. From there, the user can access two core tools: the expression calculator and the dice roller. Each tool uses a server-side proxy to communicate with the Golang backend for computation. The user can manage their profile and theme preferences in the settings section, and navigate seamlessly between all parts of the app. Throughout the experience, clear error messages and password recovery ensure that the user remains in control. This flow provides a straightforward, consistent path from first visit through everyday use of the MCP services.