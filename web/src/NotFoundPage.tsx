import { FormattedMessage } from "react-intl";
import { Link } from "react-router";

export function NotFoundPage() {
  return (
    <>
      <h1>
        <FormattedMessage id="notFound.heading" />
      </h1>
      <p>
        <Link to="/">
          <FormattedMessage id="notFound.firstPage" />
        </Link>
      </p>
    </>
  );
}
